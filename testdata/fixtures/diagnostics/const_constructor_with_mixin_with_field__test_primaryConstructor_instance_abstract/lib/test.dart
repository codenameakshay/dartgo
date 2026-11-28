mixin A {
  abstract int a;
}

class const B(this.a) with A {
  @override
  final int a;
  set a(int x) {}
}
