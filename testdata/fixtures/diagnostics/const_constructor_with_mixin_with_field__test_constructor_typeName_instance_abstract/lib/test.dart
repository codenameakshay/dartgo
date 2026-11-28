mixin A {
  abstract int a;
}

class B with A {
  @override
  int a;
  const B(this.a);
}
