void f(Future<int> future) {
  future.catchError(test: (_) => false, (e, st) {});
}
