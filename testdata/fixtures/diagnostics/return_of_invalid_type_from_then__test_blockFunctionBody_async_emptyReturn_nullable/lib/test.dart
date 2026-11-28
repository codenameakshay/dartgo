void f(Future<int> future) {
  future.then<int?>((_) => 0, onError: (e, st) async {
    return;
  });
}
