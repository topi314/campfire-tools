// usePolling calls fn every few seconds while the page is visible, for pages that several people use at the same time,
// like raffles and checklists. Hidden tabs don't ask, and catch up as soon as they are shown again.
export function usePolling(fn: () => unknown, intervalMs = 5000) {
  const visibility = useDocumentVisibility();
  const { pause, resume } = useIntervalFn(fn, intervalMs, { immediate: false });

  watch(
    visibility,
    (state, previous) => {
      if (state === "visible") {
        if (previous === "hidden") fn();
        resume();
      } else {
        pause();
      }
    },
    { immediate: true },
  );

  onBeforeUnmount(pause);
}
