Future<void> f() async {
  return foo();
}

Future<void> foo() {
  return Future.value();
}
