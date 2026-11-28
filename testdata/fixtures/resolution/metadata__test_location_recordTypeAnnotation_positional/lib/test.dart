class A {
  final int f;
  const A(this.f);
}

(int, @A(0) String) f() => throw 0;
