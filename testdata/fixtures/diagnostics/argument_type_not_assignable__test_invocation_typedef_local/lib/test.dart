typedef A(int p);
A getA() => throw '';
main() {
  A a = getA();
  a('1');
}