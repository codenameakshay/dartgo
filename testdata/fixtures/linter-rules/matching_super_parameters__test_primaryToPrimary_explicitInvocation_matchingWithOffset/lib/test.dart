class D(this.w, super.x, super.y) extends C {
  final String w;

  this : super.named();
}

class C.named(this.x, this.y) {
  final int x;
  final int y;
}
