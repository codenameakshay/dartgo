typedef F<T> = T Function();
void f<T>() { print(F<int>.missing()); print(F<int>.missing); print(dynamic<int>); print(Never<int>); print(T<int>); }
