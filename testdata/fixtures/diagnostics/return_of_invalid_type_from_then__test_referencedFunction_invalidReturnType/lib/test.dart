void f(Future<int> future, double Function(dynamic, StackTrace) callback) {
  future.then((_) => 0, onError: callback);
}
