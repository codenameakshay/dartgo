class D extends C {
  final String w;

  D(this.w, super.y, super.x);
}

class C(this.x, this.y) {
  final int x;
  final int y;
}
