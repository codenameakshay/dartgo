class C {
  String? x;
  void f(C a, C b) {
    if (a.x == null) {
      b.x = '';
    }
  }
}
