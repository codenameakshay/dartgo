class D extends C {
  final String w;

  D(super.x, this.w, super.y);
}

class C(this.x, this.y) {
  final int x;
  final int y;
}
