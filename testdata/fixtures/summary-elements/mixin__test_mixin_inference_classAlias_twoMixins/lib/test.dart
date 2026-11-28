class A1<T> {}

class A2<T> {}

class B<T> = Object with A1<T>, A2<T>;

class Base implements A1<int> {}

class C = Base with B;
