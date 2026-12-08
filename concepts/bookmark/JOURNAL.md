# Bookmark: design journal

Why Bookmark is designed the way it is. The `Spec` in `bookmark.go` says what the concept is now; this records the decisions behind it, oldest first. Add an entry whenever a decision changes the purpose, principles, actions or synchronizations.

## 2026-12-08: Items are bookmarks, borrowed from browsers and Instapaper

The read-later list is a list of bookmarks, not a new "article" or "item" concept, so people already know what saving and removing do. The purpose follows Jackson's need-focused example for browser bookmarks: "Keep links you want to come back to", not "mark a page".

Bookmark is the seed concept. Reader view, Narration and Download are generic over `Item` and use the bookmark's ID as that item, so Bookmark is first in `syncs.App.Include`.

## 2026-12-08: Bookmarks belong to a user

Bookmark is generic over `User`, and every action and query is scoped by user ID. Handlers return 404 for another user's bookmark, so its existence isn't revealed.

## 2026-12-08: No Archive concept

Instapaper and Pocket have Archive. We left it out: Bookmark is the list, and "done with it" will come from Reading progress (Unread, In progress and Finished tabs), as a synergistic composition in the spirit of Gmail's built-in labels. A separate Archive would duplicate that purpose, which is Jackson's redundancy. Following from that, finishing an article never hides it automatically.

## 2026-12-08: Remove is final

Remove takes a link off the list for good, with no trash. A synchronization makes it also forget the article text and narration, so nothing outlives its bookmark (see `syncs/JOURNAL.md`).
