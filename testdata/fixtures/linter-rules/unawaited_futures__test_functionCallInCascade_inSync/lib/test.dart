void foo() {
  C()..doAsync();
}
class C {
  Future<void> doAsync() async {}
}
