void f(Future<int> future, void Function() g) {
  future.catchError((e, st) => g());
}
