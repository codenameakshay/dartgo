class I<T> {}
class A implements I<int> {}
class B extends A {}
augment class B implements I<String> {}
