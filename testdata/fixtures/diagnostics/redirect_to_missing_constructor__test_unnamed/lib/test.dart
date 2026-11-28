class A implements B{
  A.name() {}
}
class B {
  factory B() = A;
}