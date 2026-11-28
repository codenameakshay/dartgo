class A implements C {
  A.named();
}

typedef B<T> = T;

class C {
  factory C() = B<A>.named;
}
