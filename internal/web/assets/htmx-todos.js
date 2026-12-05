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

htmx.defineExtension("todos", {
  // Returning false would cancel the event, so nothing is returned.
  onEvent(name, evt) {
    if (name === "htmx:sendError" || name === "htmx:timeout") failed(evt.target, evt.detail.requestConfig.verb);
    if (name === "htmx:beforeSwap") keptScroll = window.scrollY;
    if (name === "htmx:afterSwap" && keptScroll !== null && evt.target.hasAttribute("autofocus")) {
      const y = keptScroll;
      evt.target.addEventListener("focus", () => window.scrollTo(0, y), { once: true });
    }
    if (name === "htmx:afterSettle") keptScroll = null;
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
