void Function() f(C? c1, C c2) {
  return c1 ?? c2;
}
class C {
  void call() {}
}
