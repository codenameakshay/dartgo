void f(Future<int> future, String? Function(dynamic, StackTrace) cb) {
  future.catchError(cb);
}
