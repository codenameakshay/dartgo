void f(Future<void> future, Future<void> Function({Object a}) callback) {
  future.then<void>((_) {}, onError: callback);
}
