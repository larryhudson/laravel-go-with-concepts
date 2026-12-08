# Concept design, from *The Essence of Software*

A digest of Daniel Jackson's *The Essence of Software* (2021), limited to what matters when designing a concept here. Each section ends with how this codebase applies it. Read it when designing a new concept, judging whether a feature deserves to be one, or deciding how tightly to synchronize.

## Contents

- What a concept is
- Purposes
- Operational principles
- State and actions
- Composition by synchronization
- Dependence
- Mapping to the interface
- Specificity: one concept, one purpose
- Familiarity
- Integrity
- Design checklist

## What a concept is

A concept is a self-contained unit of user-facing functionality with a well-defined purpose. Examples: Trash, Style, Reservation, Label, Upvote. A concept definition has five parts:

- **Name**: short and familiar where possible.
- **Purpose**: the need it serves.
- **State**: what it remembers, as sets and relations.
- **Actions**: the steps users (or the system) take that read or change the state.
- **Operational principle**: the archetypal scenario showing how the actions fulfil the purpose.

Three properties matter most:

- **Freestanding.** A concept can be understood, designed and implemented by itself, without reference to other concepts.
- **Generic.** Most concepts work on any kind of item. Trash holds "items", not files. Genericity distils a concept to its essence and lets it be reused.
- **Invented and refined.** Every concept was invented by someone for a reason, and widely used ones have been polished over years. Reusing one inherits that polish.

Jackson suggests a data-model check: break the app's entity-relation diagram into small pieces that overlap on entities but not on relations. Each piece is one concept's state. Designing the other way, give each concept its own "micromodel" and merge them on shared entities.

*Here:* `concept.Spec` has exactly these five parts. Generic types go in `Types` (`"Item"`). Each concept owns its tables, and they share only the item ID, so the merged data model is these micromodels joined on IDs.

## Purposes

Start every concept with the question "what is it for?" Users need the purpose before they can use a concept, and manuals that explain only behaviour leave novices lost. A good purpose is:

- **Cogent**: an intelligible need, not a vague hint ("break up ideas" is vague; "allow different margins on different pages" is clear).
- **Need-focused**: a user need, not a restatement of behaviour. A bookmark's purpose is not "mark a page" but "make it easier to revisit a page later". If the wording raises a question (on another device?), that is progress.
- **Specific**: distinguishes this concept from others ("make the user happy" fits everything).
- **Evaluable**: you can check the operational principle against it. Trash's "allow undoing of deletion" is evaluable; "prevent accidental removal" isn't, because it depends on whether users also empty the trash by accident.

Avoid metaphors when explaining purposes. Ask whose purpose a concept serves: the user's or the company's. A concept without a purpose is usually an internal mechanism leaking into the interface (an editor's buffer, for example).

*Here:* `Purpose` is the first line of each concept in `/guide`, so it must pass these four tests in plain words.

## Operational principles

The operational principle is the key to understanding a concept. It is a short story of the form "after you do X, then Y happens", showing how the purpose is fulfilled. Trash: after you delete an item, you can restore it until you empty the trash; after you empty the trash, the space is reclaimed. A principle may need several scenarios, and the archetypal one is not always the simplest one: Style's principle edits a shared style and watches every paragraph using it change.

Technically the principle adds nothing, because every scenario follows from the action definitions. Its value is that it explains why the concept is designed as it is. If you can't write a compelling principle, or can't even list actions, it probably isn't a concept, or it is part of a bigger concept you haven't found yet.

*Here:* each `Principle` is one scenario with an `ID`, and `TestPrinciples` runs each story against the real actions. The guide shows principles under "How it works".

## State and actions

State is the least the concept must remember to support its actions. Write it abstractly as relations (`recording: Item -> Recording`), not as table layouts. Actions include those taken by the system or by other parties, not only the user (a restaurant can retract a table that could be reserved).

Complex conditionals inside an action are a warning sign. The action may really be several actions, the concept may be overloaded, or missing synchronization may be leaving states the action shouldn't have to handle.

*Here:* `State` is a developer-facing sketch in this notation. Actions dispatch past-tense events, which is what makes them synchronizable.

## Composition by synchronization

Concepts are not nested inside one another. An app is a set of concepts running side by side, all exposed to the user on equal terms. They are composed by **synchronizing actions**: "when action A happens in one concept, action B happens in another". Synchronization never adds behaviour a concept couldn't already have. It only rules out some sequences, or performs some actions automatically.

Jackson describes three kinds of composition:

- **Free**: the concepts run independently, with only bookkeeping so they agree on what exists. Deleting a task clears its labels; without that, a search by label returns tasks that no longer exist.
- **Collaborative**: the concepts work together through automation, such as an email filter that applies a label when a message arrives.
- **Synergistic**: one concept helps another fulfil its purpose. Trash is a folder, so everything that works on folders (listing, sorting, moving out) also works on the trash. Perfect synergy is rare, and partial synergy has edge cases.

Getting the amount right is a core design decision:

- **Over-synchronization** takes control from the user. Jackson's example: in Apple Calendar, deleting an invitation also declined it, so you couldn't clear a spam invite without confirming your address to the spammer. Tighter coupling means more automation but less flexibility.
- **Under-synchronization** leaves orphaned or inconsistent state and makes users do work by hand. His example: a Google Group set to "anyone can ask" whose join page nobody outside the group could reach.

Process: choose the concepts first, then synchronize. Start with syncs that rule out bad behaviour (orphans), then add automation, leaving the user enough control. Automations can be defaults for novices, with finer control for experts.

*Here:* `concept.On`/`OnQueued` declare synchronizations in `syncs/`, each with a sentence. `bookmark.Remove → reader.Forget, narration.Forget` is free composition (bookkeeping). `bookmark.Save → reader.Extract` is collaborative (automation). Narration is not started on save, which would be over-synchronization: a slow service would run for every save and the user would lose control. "Narrate new saves" could later be an opt-in setting.

## Dependence

Concepts don't depend on each other to work. Dependence in an app means that including one concept only makes sense if another is present: comments make sense only with posts. Draw a dependence diagram, with each concept after the ones it needs. It shows:

- the order to design and build in, so every step is a coherent subset;
- smaller subsets of the app worth considering;
- the order to explain concepts in, so each is motivated when introduced, with no forward references.

Grow an app a concept or two at a time from a few seed concepts. A concept that more others depend on is better used.

*Here:* `syncs.App.Include` is in dependence order (Bookmark, then Reader view, then Narration and Download), and the guide follows that order.

## Mapping to the interface

Mapping turns actions into gestures (buttons, links) and state into views. Map each concept on its own first, then decide how the concepts sit together on screens. Every action should be reachable when it's relevant, and the state should be visible when the user needs it. Check the design against the operational principle and the action sequences users will really perform, not just single actions.

An interface made simpler than its concepts backfires. Gmail shows labels on conversations although they belong to messages, and filters then behave unpredictably. If a concept needs unusual widgets, the concept itself may be baroque. Look at how other apps map the same concept.

Jackson places usability problems on three levels: physical (can you see and press it), linguistic (do the words and icons make sense), and conceptual (is the underlying concept sound). Concepts are the third level and the most neglected.

*Here:* handlers are the mapping. Every action needs a gesture or a synchronization; Narration's Forget shipped without a button until it was added.

## Specificity: one concept, one purpose

Concepts and purposes should be one-to-one. The violations are:

- **A concept without a purpose**: a mechanism exposed by mistake.
- **A purpose without a concept**: a missing concept. Email has no "correspondent" concept, so searching for a person's messages is unreliable.
- **Redundancy**: two concepts for one purpose (Gmail's categories next to labels; Apple Mail's filters and rules). Users learn two ways to do one thing.
- **Overloading**: one concept with several purposes, which arises in four ways:
  - *false convergence*: the designer thought two purposes were one;
  - *denied purpose*: a real need was ignored and users bend an existing concept to meet it;
  - *emergent purpose*: users find a new use over time, often in conflict with the original one;
  - *piggybacking*: a new purpose is hitched onto an old concept to save effort (Epson put paper feed into the paper-size menu).

If a purpose can only be written in parts, test whether it is coherent:

- **Reformulation**: can it be restated as one purpose without parts?
- **Common stakeholders**: do all the parts benefit the same people?
- **Common mission**: do the parts serve the same higher goal?
- **Non-conflict**: is there no scenario where a user wants one part but not another?

If it fails, split the concept. Facebook's Like mixes three purposes and splits into three concepts that already exist elsewhere: reaction (Slack), recommendation (Netflix's thumbs) and profiling for ads. A composition of familiar concepts beats one idiosyncratic concept.

*Here:* this is why there's no Archive concept and why Download is separate from Narration. Each has its own purpose, so each is its own package.

## Familiarity

Know when not to invent. If an existing concept meets the purpose, reuse it: users already understand it, and it has already been through the refinements that remove misfits. Before inventing, brainstorm existing concepts, including ones from other domains. If a familiar concept only partly fits, compose it with another familiar concept rather than modifying it; extending it can break familiarity (Lightroom's export presets). When several outcomes of an action seem equally plausible, the design is probably at fault. Good design feels inevitable.

*Here:* Bookmark, Reader view, Listen and Download are borrowed from browsers, Instapaper, podcast apps and streaming apps.

## Integrity

Synchronization may remove behaviours but must never make a concept break its own specification. When concepts are assembled wrongly, one concept interferes with another, and users' mental models stop matching what happens. Jackson's example: Google Drive's local `.gdoc` files are only links to cloud documents, so a user who moved them out of the synced folder found that sync deleted the cloud copies, and the "files" he kept pointed at nothing. The synchronization concept promises that a moved file still exists; the cloud-document concept broke that promise. Make sure every interaction between concepts can be read as a synchronization, and that a concept claiming to be generic treats every kind of item the same.

*Here:* concepts can't import each other (`concepttest.Independent`), so the only way they interact is through a declared sync in `syncs/`.

## Design checklist

- Is there a familiar concept for this purpose already?
- Does the purpose pass cogent, need-focused, specific and evaluable, and is it the user's purpose?
- Is there a compelling operational principle? If not, is this really a concept?
- Is the concept generic, referring to other things only by ID?
- Does it duplicate an existing concept's purpose (redundancy), or carry two purposes (overloading)?
- Which syncs prevent bad states? Which automations help without taking control away? Is anything over- or under-synchronized?
- Where does it sit in the dependence order?
- Does every action have a gesture or a sync, and is the state visible when needed?
- Is every interaction with other concepts a declared synchronization?
