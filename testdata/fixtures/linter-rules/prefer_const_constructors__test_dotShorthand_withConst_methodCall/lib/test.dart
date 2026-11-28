class A {
  const A.tightFor({int? height});
  A copyWith({int? minWidth}) => this;
}
void f() {
  A a = const .tightFor(height: 400).copyWith(minWidth: 400);
}
