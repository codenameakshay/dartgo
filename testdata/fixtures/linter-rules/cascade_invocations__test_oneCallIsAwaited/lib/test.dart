void f() async {
  var list = await Future.value([]);
  list.forEach(print);
}
