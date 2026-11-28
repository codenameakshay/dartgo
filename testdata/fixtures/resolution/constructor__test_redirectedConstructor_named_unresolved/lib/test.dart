class A implements B {
  A();
}

class B {
  factory B() = A.named;
}
