mixin A {
  abstract int a;
}

class B with A {
  @override
  int a;
  const new(this.a);
}
