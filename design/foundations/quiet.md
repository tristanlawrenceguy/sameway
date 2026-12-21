# The quiet layer

Accessible does not mean permanently labelled. An interface that shouts
"Added by assistant, edited by assistant at 20:24" on every block, with an
Edit and a Remove button beside it, is noisy for everyone and no more usable
for anyone.

So Sameway separates **being available** from **being visible**.

## The rule

Chrome is present for everyone at all times, and visible on demand.

Present means: in the DOM, in the tab order, in the accessibility tree, with
a real accessible name, hittable at its own coordinates. Screen reader users
and agents have it continuously. It is faded to `opacity: 0` until the group
it belongs to is hovered, or something inside that group takes focus.

What is never used for this: `display: none`, `visibility: hidden`, the
`hidden` attribute, `aria-hidden`, `inert`, or `tabindex="-1"`. Every one of
those removes the control from screen reader users too, which is the
opposite of the goal. A test asserts that none of them appear in the quiet
layer.

```html
<li class="sw-block sw-reveal">
  … the component …
  <div class="sw-bar sw-quiet">
    <span class="sw-badge sw-badge--assistant" data-component="badge" data-tone="assistant" data-actor="assistant">Assistant</span>
    <a class="sw-link">Edit<span class="sw-visually-hidden"> card</span></a>
    <button class="sw-button">Remove<span class="sw-visually-hidden"> card</span></button>
  </div>
</li>
```

`.sw-reveal` marks the group. `.sw-quiet` marks what fades. Layout never
shifts, because the bar is positioned and the space is always reserved.

## Always on where fading would strand someone

- coarse pointers and touch screens, which have no hover
- `prefers-contrast: more`
- forced-colours modes, where opacity is unreliable
- workspaces with `ui.controls: visible` in `workspace.yaml`

Where it is always on, a block's bar takes its own row under the content
instead of floating over the corner: a bar that never fades would cover
the top of the content for good, and a tap meant for a title would land on
Remove. Where it fades, focus inside a block's content does not reveal the
bar, for the same reason; it shows when focus reaches it, one Tab later.

## In a bar, one control

A block in the bar along the top or the bottom offers Expand alone, and
Remove is on the block's own page, where Expand leads. Two controls in a
bar took a row of a phone's header to themselves: 52 of its 239 pixels,
and at 400% zoom, where the screen is 256 pixels tall, most of what was
left. With one, the block and its control share a line from 360 pixels
wide up to the sidebar, and the header is 191. Nothing is lost: WCAG's
Reflow says content moved is not content lost "so long as users are
still able to access the content", and the way there is a link by name,
`Expand Search`, then a button by name, `Remove Search`, for a keyboard,
a screen reader and an agent alike. A block on the page itself keeps
both where it is. Not done instead: a More disclosure (the controls
leave the accessibility tree while it is closed, so an agent cannot find
Remove until it opens something it has no reason to), and an edit mode
(a state to discover, against "there is no edit page" above).

## Compact labels, complete names

A control in a quiet bar shows one word. The rest of its name is real text
in a visually hidden span, so the accessible name stays unique and
meaningful: "Edit" reads as "Edit card", "Remove" as "Remove table". That is
the `context` prop on button and link. It matters because a screen reader
user listing the buttons on a page, and an agent targeting one by role and
name, both need to tell them apart.

## What stays visible

Nothing. A block at rest is its content on a surface: no rail, no badge, no
timestamp, and no reserved space for chrome.

That is possible because provenance is a **moment**, not a property. When
something changes, it glows in the colour of whoever changed it, for about a
second and a half, and then the page is calm again. The fact is delivered
when it becomes true, to the person who is watching, and then it stops
taking up room. See [motion.md](motion.md).

Nothing is lost when the glow fades:

| Who needs it | Where it is |
|---|---|
| The person watching | the glow, in the actor's colour |
| A screen reader user | a visually hidden line on each block: "Added by the assistant." |
| An agent | `data-actor` on every block |
| Anyone, later | the change receipt under the reply, and the activity log |

A change marker never outlives the change. It reports the exchange the page
is showing and nothing older, so a block edited once does not keep glowing
on every load.

## Editing

There is no edit page and no settings form. A person changes the words where
the words are: the Edit control in the quiet bar swaps the block's text for
real, labelled form fields in place, and Save posts them.

That control is added by `base/09-edit.js`, never rendered by the server, so
it cannot exist in a browser that could not honour it. Where it is missing,
the way to change something is to ask the assistant, which is the way to
change everything else anyway.

A component declares what is editable by marking the element that carries
each prop:

```html
<h3 class="sw-card__title" data-prop="title">Groceries</h3>
```

Only text a component actually shows is markable. Layout, tone, ids, and
ordering have no controls at all, because they are the assistant's to set.

## Progressive disclosure

Detail that most people do not need most of the time goes in a
`disclosure`: closed by default, with a summary that says what is inside and
how many items, so nobody has to open it to find out.

The content of a closed `<details>` is not in the accessibility tree. That
is what makes it quiet, and it is the one case where hiding really does hide
it from everyone equally. So anything behind a disclosure is also somewhere
else in full: the activity log is at `/activity` and `/api/activity`.

## For agents

Nothing special is required. Query and click as usual.

```
[data-block-id] .sw-bar button      per-item controls, always present
role=button, name="Remove card"     the way to target one
details[data-component=disclosure]  closed detail; click the summary to open
```

Browser automation reports `opacity: 0` elements as visible, because
visibility checks look at layout and `visibility`, not opacity. A faded
control is clickable without hovering first.
