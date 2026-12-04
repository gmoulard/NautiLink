import 'package:flutter_native_contact_picker/flutter_native_contact_picker.dart';

/// Personne choisie dans le répertoire du téléphone : son nom et le numéro
/// touché (RG-CTC-07).
typedef PersonneDuRepertoire = ({String? nom, String? telephone});

/// Ouvre le sélecteur de contacts du système (Android, iPhone) et rend la
/// personne et le numéro choisis, ou `null` si le navigateur annule
/// (RG-CTC-07, D-232). Le sélecteur du système ne demande aucune
/// autorisation : l'application ne lit que le contact choisi. Remplaçable
/// dans les essais.
Future<PersonneDuRepertoire?> Function() choisirDansRepertoire =
    _selecteurDuSysteme;

Future<PersonneDuRepertoire?> _selecteurDuSysteme() async {
  final c = await FlutterNativeContactPicker().selectPhoneNumber();
  if (c == null) return null;
  final numero = c.selectedPhoneNumber ?? c.phoneNumbers?.firstOrNull;
  return (nom: c.fullName, telephone: numero);
}

/// Numéro du répertoire sans les espaces, points, tirets et parenthèses
/// d'affichage (« 06 12-34.56 78 » → « 0612345678 ») ; `+` gardé.
String? numeroDuRepertoire(String? numero) {
  final n = numero?.replaceAll(RegExp(r'[\s.\-() ]'), '');
  return n == null || n.isEmpty ? null : n;
}
