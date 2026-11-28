class A implements B {
  A();
}

class B {
  factory B.named() = A;
}
