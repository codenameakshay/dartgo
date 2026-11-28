typedef A<T> = T?;
void f1(A a) {}
void f2(A<int> a) {}
void f3(A<int>? a) {}
