class C {
  String? x;
  String? f(String s) {
    if (x == null)
      x = s;
    return x;
  }
}
