void f(Future<void> future) {
  future.then((_) {}, onError: (String a) {});
}
