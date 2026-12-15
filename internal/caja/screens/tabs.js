const find = (selector) => document.querySelector(selector);
const views = ["products", "day", "insights"];
/** What each view does when it opens: the day and the insights reload, the products stay as they are. */
const openers = {};

export function onOpen(view, opener) {
  openers[view] = opener;
}

export function show(view) {
  for (const each of views) {
    find(`#${each}-view`).hidden = each !== view;
    if (each === view) find(`#tab-${each}`).setAttribute("aria-current", "page");
    else find(`#tab-${each}`).removeAttribute("aria-current");
  }
  find("#problem").hidden = true;
  openers[view]?.();
}

for (const view of views) find(`#tab-${view}`).addEventListener("click", () => show(view));
