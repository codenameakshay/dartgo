const dynamic value = null;
void f([int x = value]) {}
void g([int? x = value]) {}
void h<T>([T? x = value]) {}
