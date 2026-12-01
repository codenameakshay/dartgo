class A {
  A get next => this;
  A m() => this;
  int n() => 0;
}

A make() => A();
var value = make().next.m().n();
