void f(Future<bool> p) async {
  !(await p);
}
