// The app's own behaviour around htmx, as one extension that the body switches
// on with hx-ext. Focus after a swap and the status text are the server's
// (autofocus and an out-of-band swap), so this is only what needs script.
const template = document.getElementById("notice-template");

// No answer at all: the connection failed, or the request timed out. An error
// status is an answer, and is shown in the panel instead. A form post says the
// change may not have been made; anything else, such as the request that loads
// a dialog, changed nothing, so it must not say that.
function failed(elt, verb) {
  // Only a modal one counts: the design page draws an open notice in the flow.
  if (document.querySelector("dialog.notice:modal")) return;
  const post = verb === "post";
  const dialog = template.content.firstElementChild.cloneNode(true);
  // Text only: nothing here is markup.
  dialog.querySelector(".notice__title").textContent = post ? "The change was not sent" : "The server did not answer";
  dialog.querySelector(".notice__message").textContent = post
    ? "The server did not answer. The page is as it was, and the issue may not have been updated."
    : "Nothing was changed. The page is as it was.";
  dialog.addEventListener("close", () => {
    dialog.remove();
    if (!elt.isConnected) return;
    if (dialog.returnValue === "retry") return post ? elt.requestSubmit() : elt.click();
    // A form's button lost focus when htmx disabled it for the request, so the
    // dialog has nothing of the page's to return to.
    const control = post ? elt.querySelector("button") : elt;
    if (control) control.focus();
  });
  document.body.append(dialog);
  dialog.showModal();
}

// The swapped panel takes focus through autofocus, and htmx focuses it without
// preventScroll, so the browser scrolls a panel taller than the window up to
// its top and the view header above it leaves the screen. The page stays where
// it was; htmx still moves the focus. The new panel's own focus listener puts
// the scroll back: the browser scrolls before it sends focus, in the same task,
// so nothing is painted in between.
let keptScroll = null;

// A choice in the filter or Display popover swaps in a new view header, which
// takes the open popovers with it. They are noted before the swap and opened
// again as soon as the new header is in, in the same task, so no frame shows
// them closed; each keeps its button as its anchor. htmx focuses the panel
// after that, so focus goes back to the same choice once the swap settles, and
// several choices can be made in a row.
let keptPopovers = null;

// Today's Done and dropped fold is drawn folded, so a swap of the panel would
// fold it again after every pick. Whether it was open is noted before the swap
// and set on the new panel's fold in the same task, found by its id.
let keptFold = false;

// The issue selected on a view's page is page state, not part of the address:
// its panel names it, and every request from the page carries it, so a list
// swapped by a pick or a filter keeps the panel on it. A panel a page load
// drew names none, so a list swap may move it on.
function selectedIssue() {
  return document.getElementById("issue-panel")?.dataset.selected || null;
}

// Choosing an issue marks its row at once, before the answer, and the answer
// only brings the panel. If no answer comes, the mark goes back to the row
// that had it. Rows and titles are found by their data attributes. A slow
// answer dims the panel, but only after a delay, so a quick one shows nothing.
let markedBefore;
let waiting = null;

function markedIssue() {
  return document.querySelector("#list a[data-select][aria-current]")?.dataset.select ?? null;
}

function mark(id) {
  for (const row of document.querySelectorAll("#list li[data-issue]")) {
    const on = row.dataset.issue === id;
    row.classList.toggle("issue--opened", on);
    const title = row.querySelector("a[data-select]");
    if (!title) continue;
    if (on) title.setAttribute("aria-current", "true");
    else title.removeAttribute("aria-current");
  }
}

function notePopovers() {
  const open = [...document.querySelectorAll("#view-header :popover-open")];
  if (open.length === 0) return null;
  const active = document.activeElement;
  const within = open.findLast((p) => p.contains(active));
  return {
    ids: open.map((p) => p.id),
    focus: within && { id: within.id, index: [...within.querySelectorAll("a[href], button")].indexOf(active) },
  };
}

function reopenPopovers(kept) {
  // In document order, so a menu opens before the submenu nested in it.
  for (const id of kept.ids) {
    const popover = document.getElementById(id);
    const button = document.querySelector(`[popovertarget="${id}"]`);
    if (popover && button && !popover.matches(":popover-open")) {
      // The browser returns focus on Escape to what had it when a popover
      // opened, so that is its button, as when the button opened it; a nested
      // one returns none, so the listener below puts it there too.
      button.focus({ preventScroll: true });
      popover.showPopover({ source: button });
      // Its own opening sends a toggle too, so only a close removes this.
      const closed = (evt) => {
        if (evt.newState !== "closed") return;
        popover.removeEventListener("toggle", closed);
        const lost = document.activeElement === document.body || popover.contains(document.activeElement);
        if (lost && button.isConnected) button.focus({ preventScroll: true });
      };
      popover.addEventListener("toggle", closed);
    }
  }
}

function focusChoice(kept) {
  const popover = kept.focus && document.getElementById(kept.focus.id);
  const choice = popover && popover.matches(":popover-open") && popover.querySelectorAll("a[href], button")[kept.focus.index];
  if (choice) choice.focus({ preventScroll: true });
}

// A row's preview selects its issue, but it is also a link to the issue's
// page, so a click that asks for a new tab or window (a modifier key or the
// middle button) is kept from htmx and left to the browser.
document.addEventListener(
  "click",
  (evt) => {
    if (!(evt.metaKey || evt.ctrlKey || evt.shiftKey || evt.button === 1)) return;
    if (evt.target.closest("a[data-select]")) evt.stopPropagation();
  },
  true,
);

htmx.defineExtension("todos", {
  // Returning false would cancel the event, so nothing is returned.
  onEvent(name, evt) {
    if (name === "htmx:configRequest") {
      const id = selectedIssue();
      if (id) evt.detail.headers["Todos-Issue"] = id;
    }
    if (name === "htmx:beforeRequest" && evt.detail.elt?.dataset?.select) {
      markedBefore = markedIssue();
      mark(evt.detail.elt.dataset.select);
      clearTimeout(waiting);
      waiting = setTimeout(() => document.getElementById("issue-panel")?.setAttribute("data-waiting", ""), 150);
    }
    if (name === "htmx:afterRequest" && markedBefore !== undefined) {
      clearTimeout(waiting);
      document.getElementById("issue-panel")?.removeAttribute("data-waiting");
      if (!evt.detail.successful) mark(markedBefore);
      markedBefore = undefined;
    }
    if (name === "htmx:sendError" || name === "htmx:timeout") failed(evt.target, evt.detail.requestConfig.verb);
    if (name === "htmx:beforeSwap") {
      keptScroll = window.scrollY;
      keptPopovers = notePopovers();
      keptFold = document.getElementById("done-today")?.open === true;
    }
    if (name === "htmx:afterSwap" && keptScroll !== null && evt.target.hasAttribute("autofocus")) {
      const y = keptScroll;
      evt.target.addEventListener("focus", () => window.scrollTo(0, y), { once: true });
    }
    if (name === "htmx:afterSwap" && keptPopovers && evt.target.id === "view-header") reopenPopovers(keptPopovers);
    if (name === "htmx:afterSwap" && keptFold) {
      const fold = document.getElementById("done-today");
      if (fold) fold.open = true;
    }
    if (name === "htmx:afterSettle") {
      keptScroll = null;
      if (keptPopovers) focusChoice(keptPopovers);
      keptPopovers = null;
      keptFold = false;
    }
  },
  // hx-swap="modal" with hx-target at the dock: the server's dialog goes in the
  // dock and opens as a modal, so no dialog needs script of its own. showModal
  // makes the page inert and returns focus to the opener when it closes.
  handleSwap(style, target, fragment) {
    if (style !== "modal") return false;
    const dialog = fragment.querySelector("dialog");
    // Handled with nothing inserted; a falsy return would fall through to the
    // default swap.
    if (!dialog) return [];
    dialog.removeAttribute("open");
    target.replaceChildren(dialog);
    dialog.addEventListener("close", () => dialog.remove(), { once: true });
    // closedby="any" closes it on a click outside; this does the same where the
    // browser does not know the attribute yet. A click on the backdrop targets
    // the dialog itself, as does one on its padding, so the box decides. The
    // press must start outside too, or a selection dragged out of the comment
    // would close it and lose the text.
    if (!("closedBy" in dialog)) {
      const outside = (evt) => {
        const r = dialog.getBoundingClientRect();
        return evt.target === dialog && (evt.clientX < r.left || evt.clientX > r.right || evt.clientY < r.top || evt.clientY > r.bottom);
      };
      let pressedOutside = false;
      dialog.addEventListener("pointerdown", (evt) => {
        pressedOutside = outside(evt);
      });
      dialog.addEventListener("click", (evt) => {
        if (pressedOutside && outside(evt)) dialog.close();
        pressedOutside = false;
      });
    }
    dialog.showModal();
    return [dialog];
  },
});
