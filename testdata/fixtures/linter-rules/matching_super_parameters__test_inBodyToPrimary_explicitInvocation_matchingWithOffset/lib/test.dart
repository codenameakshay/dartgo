class D extends C {
  final String w;

  D(this.w, super.x, super.y) : super.named();
}

class C.named(this.x, this.y) {
  final int x;
  final int y;
}
