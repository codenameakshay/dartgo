void f<T>(T t) => t;

void bar<T>([void Function(List<T>) p = f]) {}
