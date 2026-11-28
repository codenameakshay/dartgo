class C {
  String? x;
  var y = 1;
  void f() {
    if (x == null) {
      y = 0;
      x = '';
    }
  }
}
