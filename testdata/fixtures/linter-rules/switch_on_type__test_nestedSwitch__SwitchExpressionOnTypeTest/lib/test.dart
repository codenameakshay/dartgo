void f(Type t, Object o) {
  (switch (switch(o) {_ => t}) {
    const (int) => null,
    _ => null,
  });
}
