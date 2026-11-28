typedef X<T> = T;

class A<T> {}

class B extends X<A<int>> {}
