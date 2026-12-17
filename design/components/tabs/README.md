# tabs

One row of sibling pages, such as the tabs of a workspace, with the one a
person is on marked. Each tab is a link to its page, so it works without a script and
behaves like every other link: Tab to it, Enter to go.

These are not an ARIA tablist. A tablist shows and hides panels on one page
and needs arrow keys a person has to know about; these go to pages. Show the
bar only when there are at least two places: one tab says nothing.

## Why it works this way

- **Links, not ARIA tabs.** Each tab is a page of its own, so the bar is a
  navigation of links with the one here marked; the ARIA tabs pattern is for
  panels within one page ([GOV.UK tabs](https://design-system.service.gov.uk/components/tabs/),
  [APG tabs](https://www.w3.org/WAI/ARIA/apg/patterns/tabs/)).
- **Each page is called by its tab**, Home or Garden, in the window title
  and heading, so arriving on one is heard
  ([WCAG 2.4.2](https://www.w3.org/WAI/WCAG22/Understanding/page-titled.html)).
- **The other tabs look pressable** without a pointer: underlined, as links
  on their own are; the one here has a bar, weight and the text colour, and
  keeps its bar alone in forced colours
  ([NN/g, tabs used right](https://www.nngroup.com/articles/tabs-used-right/)).
- **No two tabs with one name**, and names of a word or two.
- **A tab that has gone leads Home** after the turn that removed it, and
  an address of one that is not there gets the site's own page saying so.
- **One row at any number of tabs.** Tabs that fit are all in sight; more
  than fit scroll sideways, as the main navigation does on a phone, with a
  tab cut at the edge showing there are more. They used to wrap so that
  every tab stayed in sight, which held for a handful: measured on a
  lived-in workspace with 20 tabs, large text and wide spacing, the bar was
  787px tall at 800px wide and 1751px at 390px, the whole first screen
  before any content. Now it is 56px at every width and count (76px where
  one long name takes two lines). Tab still reaches every tab; a finger or
  a wheel moves the row and not the page
  ([WCAG 1.4.10](https://www.w3.org/WAI/WCAG22/Understanding/reflow.html)).
- **The tab here is in view when its page arrives, and the tab the
  keyboard is on is whole** (enhance.js moves the row, never the page).
  CSS alone starts the row at its first tab, so the seventeenth would open
  on a bar that marks none; and a browser leaves a tab half past the edge
  where it is when Tab reaches it (measured: 5 to 7 of 21 tabs focused
  with their names cut). Without the script the tabs all work and the
  heading says where a person is.
- **The landmark is named Tabs**, the word a person and the assistant are
  told. Canvas is the word in the code, and nobody is told it.
- **No space under a tab at wide spacing.** The setting sets paragraphs and
  list items apart; applied to tabs it doubled the bar's height.
- **The focus ring is drawn inside the tab**, where the scrolling row does
  not cut it off.

Not done, and why: a close or add button on each tab (removing a tab takes
its blocks and is asked first; the assistant adds them); a menu button on a
phone (it hides every place behind a press; the row keeps the nearest ones
in sight and the rest a swipe away); a setting for how the bar is laid out
(layout is not a person's job).
