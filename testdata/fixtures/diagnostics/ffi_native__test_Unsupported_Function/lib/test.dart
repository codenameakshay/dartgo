import 'dart:ffi';

@Native<NativeFunction<Void Function()>>()
external void Function() field;
