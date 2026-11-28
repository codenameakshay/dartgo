void f() async {
  C()..doAsync();
}
class C {
  Future<void> doAsync() async {}
}
