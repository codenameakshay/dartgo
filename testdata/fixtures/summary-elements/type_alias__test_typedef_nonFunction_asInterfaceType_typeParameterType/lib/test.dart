typedef X<T> = T;

class A {}

class B {}

class C<U> implements A, X<U>, B {}
