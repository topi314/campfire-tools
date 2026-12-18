// Reka UI pauses toasts while the window has no focus, so after switching to another window they stay until you come
// back. Here they run out anyway: the blur of the window stops before Reka UI hears it. Nothing else here listens to it.
export default defineNuxtPlugin(() => {
  window.addEventListener(
    "blur",
    (event) => {
      if (event.target === window) event.stopImmediatePropagation();
    },
    true,
  );
});
