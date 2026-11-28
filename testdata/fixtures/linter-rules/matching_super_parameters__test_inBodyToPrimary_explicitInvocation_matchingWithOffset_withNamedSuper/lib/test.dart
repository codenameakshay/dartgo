class D extends C {
  final String w;

  D(this.w, super.x, super.y, {required super.z}) : super.named();
}

class C.named(this.x, this.y, {required this.z}) {
  final int x;
  final int y;
  final int z;
}
