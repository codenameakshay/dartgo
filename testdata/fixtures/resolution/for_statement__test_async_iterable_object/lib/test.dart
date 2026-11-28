void f(Object x) async {
  await for (var (a) in x) {
    a;
  }
}
