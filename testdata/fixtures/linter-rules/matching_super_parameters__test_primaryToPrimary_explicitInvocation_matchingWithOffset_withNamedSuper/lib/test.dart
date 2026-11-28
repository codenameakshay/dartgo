class D(this.w, super.x, super.y, {required super.z}) extends C {
  final String w;

  this : super.named();
}

class C.named(this.x, this.y, {required this.z}) {
  final int x;
  final int y;
  final int z;
}
