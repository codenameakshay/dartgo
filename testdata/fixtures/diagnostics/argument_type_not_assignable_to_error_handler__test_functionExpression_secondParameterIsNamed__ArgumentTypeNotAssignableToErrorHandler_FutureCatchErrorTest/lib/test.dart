void f(Future<void> future) {
  future.catchError((Object a, {required StackTrace b}) {});
}
