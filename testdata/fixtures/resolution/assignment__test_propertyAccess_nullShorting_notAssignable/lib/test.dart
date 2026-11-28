abstract class A {
  B get b;
}
abstract class B {
  set setter(int i);
}
test(A? a) {
  a?.b.setter = null;
}
