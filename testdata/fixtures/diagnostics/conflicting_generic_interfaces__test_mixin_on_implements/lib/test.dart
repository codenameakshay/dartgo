class I<T> {}
class A implements I<int> {}
class B implements I<String> {}
mixin M on A implements B {}
