void f(Future<void> future) {
  future.catchError((String a) {});
}
