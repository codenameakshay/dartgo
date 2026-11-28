class D extends C {
  final String w;

  D(this.w, super.x, super.y);
}

class C(this.x, this.y) {
  final int x;
  final int y;
}
