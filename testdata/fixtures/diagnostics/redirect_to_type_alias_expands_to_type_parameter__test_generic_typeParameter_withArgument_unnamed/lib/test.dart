class A implements C {}

typedef B<T> = T;

class C {
  factory C() = B<A>;
}
