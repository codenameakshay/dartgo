void Function() f() {
  return C()..other();
}
class C {
  void call() {}
  void other() {}
}
