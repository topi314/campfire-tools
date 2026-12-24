export type ListSorting = { id: string; desc: boolean }[];

// LIST_PAGE_SIZE is how many rows a page of a long list has. The backend uses the same for the lists it pages.
export const LIST_PAGE_SIZE = 50;

// useListState is the page, search and order of a long list. A new search, order or anything in resetOn goes back to
// the first page. With url they are kept in the URL, so the list is the same when coming back from one of its rows.
export function useListState(options: { url?: boolean; resetOn?: () => unknown } = {}) {
  const route = useRoute();
  const router = useRouter();
  const start = (key: string) => (options.url && typeof route.query[key] === "string" ? (route.query[key] as string) : "");

  const page = ref(Math.max(1, Math.floor(Number(start("page"))) || 1));
  const search = ref(start("q"));
  const sorting = ref<ListSorting>(start("sort") ? [{ id: start("sort").replace(/^-/, ""), desc: start("sort").startsWith("-") }] : []);

  // query is the search while typing with a short delay, for requests.
  const query = refDebounced(computed(() => search.value.trim()), 250);
  // sort is the order as in the URL and the API: the column, with a "-" in front when descending.
  const sort = computed(() => (sorting.value[0] ? `${sorting.value[0].desc ? "-" : ""}${sorting.value[0].id}` : ""));

  const toFirst = () => (page.value = 1);
  // Sync, so requests never ask for the old page of a new search.
  watch([query, sort], toFirst, { flush: "sync" });
  if (options.resetOn) watch(options.resetOn, toFirst, { flush: "sync" });

  if (options.url) {
    const path = route.path;
    watch([page, query, sort], () => {
      // The page may be left already.
      if (router.currentRoute.value.path !== path) return;
      router.replace({
        query: { ...router.currentRoute.value.query, page: page.value > 1 ? String(page.value) : undefined, q: query.value || undefined, sort: sort.value || undefined },
      });
    });
  }

  return { page, search, query, sorting, sort };
}

// useTablePages lets a UTable page rows that are all loaded. The table sorts them before it cuts out the page.
export function useTablePages(page: Ref<number>, total: () => number) {
  // Fewer rows, like after a search, can leave the page behind the last one.
  watch(total, (count) => {
    if (count) page.value = Math.min(page.value, Math.ceil(count / LIST_PAGE_SIZE));
  });
  return computed({
    get: () => ({ pageIndex: page.value - 1, pageSize: LIST_PAGE_SIZE }),
    set: (value) => (page.value = value.pageIndex + 1),
  });
}
