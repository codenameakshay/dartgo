void f(Stream<int> x) async {
  await for (var (a) in x) {
    var a = 1;
    a;
  }
}
