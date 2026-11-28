void f<T>((List<T>, List<T>) x) {}

test(dynamic d) => f((d, d));
