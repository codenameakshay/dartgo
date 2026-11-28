class C {
  String? x;
  void f(C a) {
    if (a.x == null) {
      a.x = '';
    }
  }
}
