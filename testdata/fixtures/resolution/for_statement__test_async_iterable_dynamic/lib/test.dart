void f(x) async {
  await for (var (a) in x) {
    a;
  }
}
