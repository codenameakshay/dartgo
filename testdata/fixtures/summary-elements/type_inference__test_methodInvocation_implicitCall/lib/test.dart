class A {
  double call() => 0.0;
}

class B {
  A a;
}

var c = new B().a();
