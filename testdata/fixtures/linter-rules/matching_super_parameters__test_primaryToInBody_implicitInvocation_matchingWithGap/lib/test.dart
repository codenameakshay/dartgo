class D(super.x, this.w, super.y) extends C {
  final String w;
}

class C {
  final int x;
  final int y;

  C(this.x, this.y);
}
