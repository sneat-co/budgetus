// Ionic 9's <ion-split-pane> calls `window.matchMedia` on connect to evaluate
// its responsive breakpoint query. jsdom has no `matchMedia` implementation,
// so without this shim any spec that renders the app shell (which hosts
// ion-split-pane) throws an unhandled rejection. Same pattern applied across
// the Sneat fleet (contactus, remindius, renewon, taxus).
if (typeof window !== 'undefined' && !window.matchMedia) {
  window.matchMedia = (query: string): MediaQueryList =>
    ({
      matches: false,
      media: query,
      onchange: null,
      addListener: () => undefined,
      removeListener: () => undefined,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
      dispatchEvent: () => false,
    }) as MediaQueryList;
}
