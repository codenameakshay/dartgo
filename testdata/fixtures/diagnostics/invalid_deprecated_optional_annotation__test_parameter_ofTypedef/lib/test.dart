typedef Cb = void Function([@Deprecated.optional() int? p]);
void f(Cb cb) {
  cb();
}
