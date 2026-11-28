class A {}

class B extends A {}

class S<T extends A> {
  S(T _);
}

var s = new S(new B());
