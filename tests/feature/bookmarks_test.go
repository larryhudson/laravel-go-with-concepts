package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/concepts/bookmark"
	"app/database/factories"
	"app/tests"
)

func TestGuestsAreSentToLogIn(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/login")
}

func TestSavingALinkAddsItToTheList(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("example.com/*", httpclienttest.Text("<html><head><title>Hi</title></head><body><p>Hello</p></body></html>"))
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/bookmarks", url.Values{"url": {"https://example.com/hi"}}).AssertRedirect("/")

	client.AssertDatabaseHas("bookmarks", db.Values{"user_id": user.ID, "url": "https://example.com/hi"})
	client.ActingAs(&user).Get("/").AssertOK().AssertInertia("Bookmarks/Index").
		AssertProp("bookmarks.0.url", "https://example.com/hi").
		AssertProp("bookmarks.0.fetching", false).
		AssertProp("bookmarks.0.article.content", "")
}

func TestSavingRejectsSomethingThatIsNotALink(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/").Post("/bookmarks", url.Values{"url": {"not a link"}}).AssertRedirectBackWithErrors("url")
	client.AssertDatabaseCount("bookmarks", 0)
}

func TestOtherPeoplesBookmarksAreNotFound(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client)
	owner, stranger := client.Create(factories.User), client.Create(factories.User)
	saved, err := bookmark.Save(client.Context(), owner.ID, "https://example.com/private")
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/bookmarks/%d", saved.ID)

	client.ActingAs(&stranger).Get(path).AssertNotFound()
	client.ActingAs(&stranger).Delete(path).AssertNotFound()
	client.AssertDatabaseHas("bookmarks", db.Values{"id": saved.ID})

	client.ActingAs(&owner).Get(path).AssertOK().AssertInertia("Bookmarks/Show")
	client.ActingAs(&owner).Delete(path).AssertRedirect("/")
	client.AssertDatabaseMissing("bookmarks", db.Values{"id": saved.ID})
}

func TestTheGuideIsBuiltFromTheConceptSpecs(t *testing.T) {
	client := tests.New(t)

	client.Get("/guide").AssertOK().AssertInertia("Guide").
		AssertProp("concepts.0.purpose", bookmark.Spec.Purpose).
		AssertProp("concepts.0.principles.0", bookmark.Spec.Principles[0].Says).
		AssertProp("concepts.1.worksWith.0", "When you save a link, the app fetches the article so you can read it here.")
}

func TestPeopleCanSignUpAndLogIn(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name": {"Larry"}, "email": {"Larry@Example.com"},
		"password": {"correct horse"}, "password_confirmation": {"correct horse"},
	}).AssertRedirect("/")
	client.AssertDatabaseHas("users", db.Values{"email": "larry@example.com"})

	client.Delete("/logout").AssertRedirect("/login")
	client.From("/login").Post("/login", url.Values{"email": {"larry@example.com"}, "password": {"wrong"}}).AssertRedirectBackWithErrors("email")
	client.Post("/login", url.Values{"email": {"larry@example.com"}, "password": {"correct horse"}}).AssertRedirect("/")
}
