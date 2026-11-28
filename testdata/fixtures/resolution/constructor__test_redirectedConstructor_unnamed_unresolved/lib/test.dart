class A implements B {
  A.named();
}

class B {
  factory B.named() = A;
}
