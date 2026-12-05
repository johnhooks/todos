// Keeps a keyboard or screen-reader user's place after a boosted pick, and
// says so when a request gets no answer. The forms work without it.
const status = document.getElementById("swap-status");
const template = document.getElementById("notice-template");

// htmx fires afterSettle on the new panel, so the old one, and the focus on
// its button, are gone by now. The panel takes focus without scrolling.
document.addEventListener("htmx:afterSettle", (e) => {
  const from = e.detail.requestConfig && e.detail.requestConfig.elt;
  if (!from || !from.matches(".issue__form") || !e.target.matches("section[tabindex='-1']")) return;
  e.target.focus({ preventScroll: true });
  const name = e.target.querySelector(".bar__name, .problem__heading");
  const counts = e.target.querySelectorAll(".bar .display");
  const text = [name, counts[counts.length - 1]].filter(Boolean).map((n) => n.textContent.trim()).join(", ");
  // Emptied first so the same words still read out a second time. The region
  // is outside the panel, which is replaced and would not be announced.
  status.textContent = "";
  setTimeout(() => (status.textContent = text), 50);
});

// No answer at all: the connection failed, or the request timed out. An error
// status is an answer, and is shown in the panel instead.
function failed(e) {
  if (document.querySelector("dialog.notice[open]")) return;
  const form = e.target;
  const dialog = template.content.firstElementChild.cloneNode(true);
  // Text only: nothing here is markup.
  dialog.querySelector(".notice__title").textContent = "The change was not sent";
  dialog.querySelector(".notice__message").textContent =
    "The server did not answer. The page is as it was, and the issue may not have been updated.";
  dialog.addEventListener("close", () => {
    dialog.remove();
    if (!form.isConnected) return;
    if (dialog.returnValue === "retry") return form.requestSubmit();
    // The button lost focus when htmx disabled it for the request, so the
    // dialog has nothing of the page's to return to.
    const button = form.querySelector("button");
    if (button) button.focus();
  });
  document.body.append(dialog);
  dialog.showModal();
}
document.addEventListener("htmx:sendError", failed);
document.addEventListener("htmx:timeout", failed);
