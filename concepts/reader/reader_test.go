package reader_test

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"golang.org/x/net/html"

	"app/concept/concepttest"
	"app/concepts/reader"
	"app/tests"
)

const essay = `<html><head><title>On Gardens | Field Notes</title></head><body>
<nav><a href="/">Home</a> <a href="/about">About</a></nav>
<article>
<h1>On Gardens</h1>
<p class="byline">By Ada Wren</p>
<p>A garden is a slow argument with the weather. Every spring you propose a plan, and every summer the rain, the slugs and the heat reply with their objections, and by autumn the two of you have arrived at a compromise that neither side quite intended.</p>
<p>The trick is to plant for the garden you will have, not the one in the catalogue. Perennials that shrug off drought, herbs that like being ignored, and a compost heap that turns your mistakes back into soil will carry you further than any single perfect border.</p>
<p>Most of all, a garden teaches patience: the oak you plant is for somebody else, and the pleasure is in knowing it.<script>alert("stolen")</script></p>
</article>
<footer>Subscribe to our newsletter</footer>
</body></html>`

func TestPrinciples(t *testing.T) {
	concepttest.Principles(t, reader.Spec, map[string]func(*testing.T){
		"read": func(t *testing.T) {
			client := tests.New(t)
			httpclienttest.New(client).Respond("example.com/gardens", httpclienttest.Text(essay))

			if err := reader.Extract(client.Context(), 41, "https://example.com/gardens"); err != nil {
				t.Fatal(err)
			}

			article := find(t, client.Context(), 41)
			if article.Status != reader.Ready || !strings.Contains(article.Title, "On Gardens") {
				t.Errorf("article = %q (%s), want a ready article titled On Gardens", article.Title, article.Status)
			}
			if !strings.Contains(article.Content, "slow argument with the weather") {
				t.Errorf("content is missing the article text: %q", article.Content)
			}
			for _, clutter := range []string{"newsletter", "<script", "About</a>"} {
				if strings.Contains(article.Content, clutter) {
					t.Errorf("content still has %q", clutter)
				}
			}
		},
		"unreadable": func(t *testing.T) {
			client := tests.New(t)
			httpclienttest.New(client).Respond("example.com/gone", httpclienttest.Status(404))

			if err := reader.Extract(client.Context(), 42, "https://example.com/gone"); err != nil {
				t.Fatal(err)
			}

			article := find(t, client.Context(), 42)
			if article.Status != reader.Failed || !strings.Contains(article.Problem, "404") || article.URL != "https://example.com/gone" {
				t.Errorf("article = %+v, want a failed article explaining the 404", article)
			}
		},
	})
}

func find(t *testing.T, ctx context.Context, item int64) reader.Article {
	t.Helper()

	article, err := reader.Find(ctx, item)
	if err != nil {
		t.Fatal(err)
	}
	if article == nil {
		t.Fatalf("no article recorded for item %d", item)
	}

	return *article
}

const kit = `<div><h2>Kit</h2><ul><li><p>A jacket that   breathes.</p></li><li>Wool <em>socks</em>.</li></ul>` +
	`<p> </p><blockquote><p>Pack light.</p></blockquote><div>Loose text outside any block.</div><pre>tar -xzf kit.tgz</pre></div>`

func TestParagraphsAreTheInnermostBlocksInReadingOrder(t *testing.T) {
	got := reader.Paragraphs(kit)

	want := []string{"Kit", "A jacket that breathes.", "Wool socks.", "Pack light.", "Loose text outside any block.", "tar -xzf kit.tgz"}
	if !slices.Equal(got, want) {
		t.Errorf("Paragraphs = %q, want %q", got, want)
	}
}

// The reader page finds paragraphs only by data-paragraph, so the numbered
// blocks must be exactly the paragraphs, numbered from 0 in reading order.
func TestReadContentNumbersTheSameParagraphs(t *testing.T) {
	client := tests.New(t)
	content := kit + `<p>Text with <br> a break.</p><table><tr><th>Item</th><td>Tent <b>(2kg)</b></td></tr></table>` +
		`<figure><img src="map.png"><figcaption>The route.</figcaption></figure><div><div> </div></div><p>Last.</p>`
	if err := model.Create(client.Context(), &reader.Article{ItemID: 43, Status: reader.Ready, Content: content}); err != nil {
		t.Fatal(err)
	}

	read := find(t, client.Context(), 43)

	doc, err := html.Parse(strings.NewReader(read.Content))
	if err != nil {
		t.Fatal(err)
	}
	var numbered []string
	for node := range doc.Descendants() {
		for _, attr := range node.Attr {
			if attr.Key == "data-paragraph" {
				if attr.Val != strconv.Itoa(len(numbered)) {
					t.Errorf("paragraph %d is numbered %q", len(numbered), attr.Val)
				}
				numbered = append(numbered, strings.Join(strings.Fields(textIn(node)), " "))
			}
		}
	}
	if want := reader.Paragraphs(content); len(want) == 0 || !slices.Equal(numbered, want) {
		t.Errorf("numbered blocks = %q, want Paragraphs %q", numbered, want)
	}
}

func textIn(node *html.Node) string {
	var text strings.Builder
	for inner := range node.Descendants() {
		if inner.Type == html.TextNode {
			text.WriteString(inner.Data)
		}
	}

	return text.String()
}
