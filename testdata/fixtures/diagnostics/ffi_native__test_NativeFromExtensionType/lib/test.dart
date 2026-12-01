import 'dart:ffi';

extension type const NativeWrapper(Native<Void Function()> it) {
  const NativeWrapper.voidFunction() : it = const Native<Void Function()>();
}

@NativeWrapper.voidFunction()
void f() {}
