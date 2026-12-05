// The app's own behaviour around htmx, as one extension that the body switches
// on with hx-ext. Focus after a swap and the status text are the server's
// (autofocus and an out-of-band swap), so this is only what needs script.
const template = document.getElementById("notice-template");

// No answer at all: the connection failed, or the request timed out. An error
// status is an answer, and is shown in the panel instead.
function failed(form) {
  if (document.querySelector("dialog.notice[open]")) return;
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

htmx.defineExtension("todos", {
  // Returning false would cancel the event, so nothing is returned.
  onEvent(name, evt) {
    if (name === "htmx:sendError" || name === "htmx:timeout") failed(evt.target);
  },
});
