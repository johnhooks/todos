// Upgrades a copy link to a copy button. Anything it cannot do, it leaves to
// the link, which shows the same text.
document.addEventListener("click", (e) => {
  const link = e.target.closest("a[data-copy]");
  if (!link || e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) {
    return;
  }
  e.preventDefault();
  const text = fetch(link.href).then((r) => {
    if (!r.ok) throw new Error(r.statusText);
    return r.text();
  });
  // Safari only copies inside the click, so it is given the promise of the
  // text, not the text.
  const copied = window.ClipboardItem
    ? navigator.clipboard.write([
        new ClipboardItem({ "text/plain": text.then((t) => new Blob([t], { type: "text/plain" })) }),
      ])
    : text.then((t) => navigator.clipboard.writeText(t));
  copied.then(
    () => {
      const status = link.parentElement.querySelector(".issue__action-status");
      link.classList.add("issue__action--copied");
      status.textContent = link.dataset.copied;
      clearTimeout(link.timer);
      link.timer = setTimeout(() => {
        link.classList.remove("issue__action--copied");
        status.textContent = "";
      }, 1500);
    },
    () => location.assign(link.href),
  );
});
