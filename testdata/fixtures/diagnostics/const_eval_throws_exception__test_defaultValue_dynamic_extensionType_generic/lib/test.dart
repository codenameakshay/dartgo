extension type E<T>(int it) {}
const dynamic a = 0;
const dynamic b = '';
void f<T>([E<T> x = a]) {}
void g<T>([E<T> x = b]) {}
