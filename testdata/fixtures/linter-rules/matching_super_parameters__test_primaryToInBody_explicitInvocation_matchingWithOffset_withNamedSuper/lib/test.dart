class D(this.w, super.x, super.y, {required super.z}) extends C {
  final String w;

  this : super.named();
}

class C {
  final int x;
  final int y;
  final int z;

  C.named(this.x, this.y, {required this.z});
}
