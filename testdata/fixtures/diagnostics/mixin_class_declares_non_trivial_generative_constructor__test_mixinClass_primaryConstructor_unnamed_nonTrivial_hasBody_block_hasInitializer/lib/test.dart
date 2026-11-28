mixin class A() {
  this : assert(true) {}
}
class B with A {}
