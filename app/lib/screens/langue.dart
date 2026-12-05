import 'package:flutter/material.dart';

import '../l10n/app_localizations.dart';
import '../reel/depot_reel.dart';

/// Choix « Langue » de la vraie application (RG-PRM-03) : « Langue du
/// téléphone », « Français » ou « English ». Un seul réglage, gardé sur le
/// téléphone et envoyé au compte une fois connecté, proposé dans
/// « Paramètres » et sur l'écran de connexion (D-238).
class ChoixLangue extends StatelessWidget {
  const ChoixLangue({super.key, required this.depot});

  final DepotReel depot;

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    return DropdownButtonFormField<String>(
      isExpanded: true,
      initialValue: depot.langueChoisie ?? '',
      decoration: InputDecoration(
        labelText: l.settingsLanguage,
        prefixIcon: const Icon(Icons.language),
        border: const OutlineInputBorder(),
      ),
      items: [
        DropdownMenuItem(value: '', child: Text(l.languagePhone)),
        DropdownMenuItem(value: 'fr', child: Text(l.languageFrench)),
        DropdownMenuItem(value: 'en', child: Text(l.languageEnglish)),
      ],
      onChanged: (v) {
        final choix = v == null || v.isEmpty ? null : v;
        final telephone =
            WidgetsBinding.instance.platformDispatcher.locale.languageCode;
        depot.choisirLangue(
          choix,
          effective: choix ?? (telephone == 'en' ? 'en' : 'fr'),
        );
      },
    );
  }
}
