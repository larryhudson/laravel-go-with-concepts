package reader

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"time"

	readability "codeberg.org/readeck/go-readability/v2"
	"github.com/microcosm-cc/bluemonday"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"golang.org/x/net/html"

	"app/concept"
)

//go:embed JOURNAL.md
var journal string

var Spec = concept.Spec{
	Name:    "Reader view",
	Types:   []string{"Item"},
	Purpose: "Read a page's text without the clutter.",
	State: `article: Item -> Article
title, byline, site, content: Article -> Text
paragraphs: Article -> seq Text
status: Article -> ready | failed`,
	Actions: []concept.Action{
		{Func: Extract, Summary: "Fetches a page and keeps its title and article text."},
		{Func: Forget, Summary: "Throws away the article text for a page."},
	},
	Principles: []concept.Principle{
		{ID: "read", Says: "After a page is extracted, opening it shows the article's title and text, cleanly laid out."},
		{ID: "unreadable", Says: "If a page can't be fetched or has no article in it, opening it says so and links to the original."},
	},
	Journal: journal,
}

// ArticleStatus says whether an article could be read.
type ArticleStatus string

const (
	Ready  ArticleStatus = "ready"
	Failed ArticleStatus = "failed"
)

type Article struct {
	ID        int64         `json:"id"`
	ItemID    int64         `json:"item_id"`
	URL       string        `json:"url"`
	Status    ArticleStatus `json:"status"`
	Title     string        `json:"title"`
	Byline    string        `json:"byline"`
	SiteName  string        `json:"site_name"`
	Excerpt   string        `json:"excerpt"`
	Content   string        `json:"content"`
	Problem   string        `json:"problem"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

func (Article) TableName() string { return "reader_articles" }

// Example is the article the guide shows for the example bookmark.
var Example = Article{
	ItemID:   1,
	URL:      "https://example.com/the-art-of-slow-reading",
	Status:   Ready,
	Title:    "The Art of Slow Reading",
	Byline:   "Ada Park",
	SiteName: "Example Essays",
	Excerpt:  "Reading slowly isn't a failure of speed. It's a way of paying attention.",
}

type Extracted struct {
	Item   int64
	Status ArticleStatus
}

type Forgotten struct {
	Item int64
}

var sanitizer = bluemonday.UGCPolicy()

// Extract fetches the page and records its article. A page that can't be
// read is recorded as failed rather than returned as an error, so a dead
// link doesn't retry forever...
func Extract(ctx context.Context, item int64, url string) error {
	status := Ready
	values := db.Values{"url": url, "problem": ""}

	parsed, problem := fetch(ctx, url)
	if problem != "" {
		status, values["problem"] = Failed, problem
	} else {
		values["title"] = parsed.Title()
		values["byline"] = parsed.Byline()
		values["site_name"] = parsed.SiteName()
		values["excerpt"] = shorten(parsed.Excerpt(), 300)
		values["content"] = render(parsed)
	}

	values["status"] = string(status)
	if _, _, err := model.UpdateOrCreate[Article](ctx, db.Values{"item_id": item}, values); err != nil {
		return fmt.Errorf("recording article for item %d: %w", item, err)
	}

	return event.Dispatch(ctx, Extracted{Item: item, Status: status})
}

func Forget(ctx context.Context, item int64) error {
	if _, err := model.Query[Article]().WhereEq("item_id", item).Delete(ctx); err != nil {
		return err
	}

	return event.Dispatch(ctx, Forgotten{Item: item})
}

// Find returns the article for an item, if it has been extracted, with its
// paragraphs numbered. Numbering as it's read, rather than when it's stored,
// numbers articles saved before numbering existed too.
func Find(ctx context.Context, item int64) (*Article, error) {
	article, err := model.Query[Article]().WhereEq("item_id", item).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	article.Content = number(article.Content)

	return &article, nil
}

// ForItems returns the extracted articles for the items, keyed by item,
// with their paragraphs numbered as Find numbers them.
func ForItems(ctx context.Context, items []int64) (map[int64]Article, error) {
	articles, err := model.Query[Article]().WhereIn("item_id", items).Get(ctx)
	if err != nil {
		return nil, err
	}

	byItem := make(map[int64]Article, len(articles))
	for _, article := range articles {
		article.Content = number(article.Content)
		byItem[article.ItemID] = article
	}

	return byItem, nil
}

func fetch(ctx context.Context, url string) (readability.Article, string) {
	res, err := httpclient.Timeout(20*time.Second).Get(ctx, url)
	if err != nil {
		return readability.Article{}, "The page couldn't be reached."
	}
	if res.Failed() {
		return readability.Article{}, fmt.Sprintf("The site answered with an error (%d).", res.Status)
	}

	parsed, err := readability.FromReader(bytes.NewReader(res.Body), res.URL)
	if err != nil || parsed.Node == nil {
		return readability.Article{}, "No article text was found on the page."
	}

	return parsed, ""
}

func render(article readability.Article) string {
	var html strings.Builder
	if err := article.RenderHTML(&html); err != nil {
		return ""
	}

	return sanitizer.Sanitize(html.String())
}

// shorten cuts text to at most limit characters, at a word boundary...
func shorten(text string, limit int) string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) <= limit {
		return string(runes)
	}

	cut := string(runes[:limit])
	if space := strings.LastIndex(cut, " "); space > 0 {
		cut = cut[:space]
	}

	return cut + "…"
}

// Paragraphs returns the text of each paragraph in the article content, in
// order, so paragraph n is Paragraphs(content)[n]. The content Find returns
// marks the same paragraphs with data-paragraph="n".
func Paragraphs(content string) []string {
	doc, err := html.Parse(strings.NewReader(content))
	if err != nil {
		return nil
	}

	var texts []string
	for _, p := range paragraphs(doc) {
		texts = append(texts, flatten(textOf(p)))
	}

	return texts
}

// number marks each paragraph in the content with data-paragraph="n", so the
// reader page can find paragraph n without its own idea of what counts as one.
func number(content string) string {
	if content == "" {
		return content
	}
	doc, err := html.Parse(strings.NewReader(content))
	if err != nil {
		return content
	}

	for n, p := range paragraphs(doc) {
		p.Attr = append(p.Attr, html.Attribute{Key: "data-paragraph", Val: strconv.Itoa(n)})
	}

	var numbered strings.Builder
	for node := range doc.Descendants() {
		if node.Type == html.ElementNode && node.Data == "body" {
			for child := range node.ChildNodes() {
				if err := html.Render(&numbered, child); err != nil {
					return content
				}
			}
			break
		}
	}

	return numbered.String()
}

// paragraphs are the innermost non-empty blocks, in reading order.
func paragraphs(doc *html.Node) []*html.Node {
	var found []*html.Node
	for node := range doc.Descendants() {
		if isBlock(node) && !hasBlockInside(node) && flatten(textOf(node)) != "" {
			found = append(found, node)
		}
	}

	return found
}

func flatten(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

var blocks = map[string]bool{
	"p": true, "h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"li": true, "blockquote": true, "pre": true, "div": true, "figcaption": true, "td": true, "th": true, "dd": true, "dt": true,
}

func isBlock(node *html.Node) bool {
	return node.Type == html.ElementNode && blocks[node.Data]
}

func hasBlockInside(node *html.Node) bool {
	for inner := range node.Descendants() {
		if isBlock(inner) {
			return true
		}
	}

	return false
}

func textOf(node *html.Node) string {
	var text strings.Builder
	for inner := range node.Descendants() {
		if inner.Type == html.TextNode {
			text.WriteString(inner.Data)
		}
	}

	return text.String()
}
