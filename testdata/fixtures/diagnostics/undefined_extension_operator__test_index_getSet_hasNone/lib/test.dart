class A {}

extension E on A {}

f(A a) {
  E(a)[0] += 1;
}
