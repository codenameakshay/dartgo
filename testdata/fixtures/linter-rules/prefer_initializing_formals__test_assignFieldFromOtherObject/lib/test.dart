class C {
  int? x;
  C(int? x) {
    var other = C(1);
    other.x = x;
  }
}
