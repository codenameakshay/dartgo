typedef X = A<int>?;

class A<T> {}

mixin M1 {}

mixin M2 {}

class B with M1, X, M2 {}
