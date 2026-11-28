void f(Future<void> future) {
  future.then((_) {}, onError: (e, st) {});
}
