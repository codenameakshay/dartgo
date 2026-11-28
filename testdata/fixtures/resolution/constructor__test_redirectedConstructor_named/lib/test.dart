class A implements B {
  A.named();
}

class B {
  factory B() = A.named;
}
