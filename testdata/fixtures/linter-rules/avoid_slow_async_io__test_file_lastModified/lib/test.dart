import 'dart:io';
void f(File file) async {
  await file.lastModified();
}
