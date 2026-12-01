import 'dart:ffi';
void main() {
  Pointer.fromFunction<Void Function()>(undefinedFn);
}
