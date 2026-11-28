class A {
  const A.aaa(a, {int b});
}

class C extends A {
  const C() : super.aaa(1, b: 2);
}
