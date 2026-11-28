class I<T> {}
class A implements I<int> {}
mixin M implements I<String> {}
class C = A with M;
