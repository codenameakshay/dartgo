class A {
  const A.tightFor({int? height});
}
void f() {
  A a = const .tightFor(height: 400);
}
