mixin M1 {}

mixin M2 {}

class A<T> extends Object with M1, T<int>, M2 {}
