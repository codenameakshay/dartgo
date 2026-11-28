class D(this.w, super.x, super.y) extends C {
  final String w;

  this : super.named(z: 1);
}

class C.named(this.x, this.y, {required this.z}) {
  final int x;
  final int y;
  final int z;
}
