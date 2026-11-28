class D(this.w, super.y, super.x) extends C {
  final String w;

  this : super.named();
}

class C.named(this.x, this.y) {
  final int x;
  final int y;
}
