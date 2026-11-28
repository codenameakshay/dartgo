class A {}
typedef X<T extends A> = Map<int, T>;
void f(X<String> a) {}
