class D(this.w, super.y, super.x) extends C {
  final String w;

  this : super.named();
}

class C {
  final int x;
  final int y;

  C.named(this.x, this.y);
}
