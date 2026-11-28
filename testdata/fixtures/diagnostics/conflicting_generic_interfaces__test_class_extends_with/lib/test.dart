class I<T> {}
class A implements I<int> {}
mixin B implements I<String> {}
class C extends A with B {}
