void f(Future<int> future) {
  future.then((_) => 0, onError: (e, st) {
    if (1 == 2) {
      return 7;
    } else {
      return 0.5;
    }
  });
}
