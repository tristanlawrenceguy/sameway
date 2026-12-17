// Keeps the tab a person is on, and the tab the keyboard is on, whole in view.
//
// The bar is one row that scrolls sideways when its tabs are wider than
// the page, and a page arrives with the row at its start: on the
// seventeenth tab the bar would show the first few and mark none. And a
// browser leaves a tab that is half past the edge where it is when Tab
// reaches it, its name cut. Only the row moves, never the page. Without
// this script every tab is still reached, by Tab or by scrolling the row;
// the page's heading says where a person is.
(function () {
  "use strict";
  // Moves the row so the tab is in its middle, or only as far as shows it whole.
  function show(row, tab, middle) {
    var at = tab.getBoundingClientRect(), box = row.getBoundingClientRect();
    var before = at.left - box.left, after = at.right - box.right;
    if (middle) row.scrollLeft += before - (box.width - at.width) / 2;
    else if (before < 0 || after > 0) row.scrollLeft += before < 0 ? before : Math.min(after, before);
  }
  sw.arm(".sw-tabs__list", function (row) {
    var here = row.querySelector('[aria-current="page"]');
    if (here) show(row, here, true);
    row.addEventListener("focusin", function (e) {
      var tab = e.target.closest && e.target.closest("a");
      if (tab) show(row, tab, false);
    });
  });
})();
