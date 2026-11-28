abstract class A {
  B get b;
}
abstract class B {
  operator []=(String s, int i);
}
test(A? a, String s) {
  a?.b[s] = null;
}
