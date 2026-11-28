mixin class A {
  A() : this.named();
  A.named();
}
class B with A {}
