class A<T> {}

class B<T> = Object with A<T>;
class C = A<int> with B;
