class D extends C {
  final String w;

  D(this.w, super.y, super.x) : super.named();
}

class C.named(this.x, this.y) {
  final int x;
  final int y;
}
