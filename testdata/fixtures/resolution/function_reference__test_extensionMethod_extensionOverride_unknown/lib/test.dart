class A {}

extension E on A {}

bar(A a) {
  E(a).foo<int>;
}
