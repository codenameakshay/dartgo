typedef X<T> = A<T>?;

class A<T> {}

class B {}

class C {}

class D implements B, X<int>, C {}
