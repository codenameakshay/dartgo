class A {
  const A.aaa(int p);
}

class C extends A {
  const C() : super.aaa(42);
}
