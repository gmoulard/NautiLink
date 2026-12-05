import 'package:flutter/material.dart';

import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/depot_reel.dart';
import 'compte.dart' show SupprimerCompteScreen;
import 'connexion.dart' show messageErreur;
import 'langue.dart';
import 'pied.dart';

/// « Mon compte » de l'application mobile (vraie application, D-239), sur le
/// modèle de « Mon compte » de l'Application web : adresse e-mail (affichée,
/// non modifiable par l'API), nom, « Langue » (même réglage que dans
/// « Paramètres », RG-PRM-03), « Lien public pour mes nouvelles navigations »
/// (RG-PAR-15) et « Supprimer mon compte » (RG-CPT-14, aussi dans
/// « Assistance »).
class MonCompteScreen extends StatefulWidget {
  const MonCompteScreen({super.key});

  @override
  State<MonCompteScreen> createState() => _MonCompteScreenState();
}

class _MonCompteScreenState extends State<MonCompteScreen> {
  final _nom = TextEditingController();
  bool _nomLu = false;
  bool _occupe = false;
  String? _erreur;

  @override
  void dispose() {
    _nom.dispose();
    super.dispose();
  }

  Future<void> _enregistrerNom(DepotReel depot) async {
    final l = AppLocalizations.of(context);
    setState(() {
      _occupe = true;
      _erreur = null;
    });
    try {
      await depot.modifierNom(_nom.text);
    } catch (e) {
      if (mounted) setState(() => _erreur = messageErreur(l, e));
    } finally {
      if (mounted) setState(() => _occupe = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final depot = DepotScope.of(context) as DepotReel;
    final profil = depot.profil;
    if (!_nomLu && profil != null) {
      _nom.text = profil.nom;
      _nomLu = true;
    }
    final nom = _nom.text.trim();
    final change = profil != null && nom.isNotEmpty && nom != profil.nom;
    final rouge = Theme.of(context).colorScheme.error;
    return Scaffold(
      appBar: AppBar(title: Text(l.menuAccount)),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (profil != null) ...[
            Text.rich(
              key: const Key('account-email'),
              TextSpan(
                children: [
                  TextSpan(text: '${l.accountEmail} '),
                  TextSpan(
                    text: profil.email,
                    style: const TextStyle(fontWeight: FontWeight.w700),
                  ),
                  if (!profil.emailVerifie)
                    TextSpan(text: ' ${l.accountEmailNotVerified}'),
                ],
              ),
            ),
            const SizedBox(height: 16),
            TextField(
              key: const Key('account-name'),
              controller: _nom,
              maxLength: 100,
              autofillHints: const [AutofillHints.name],
              textCapitalization: TextCapitalization.words,
              decoration: InputDecoration(
                labelText: l.name,
                border: const OutlineInputBorder(),
              ),
              onChanged: (_) => setState(() {}),
            ),
            Align(
              alignment: Alignment.centerRight,
              child: FilledButton(
                key: const Key('account-name-save'),
                onPressed: change && !_occupe
                    ? () => _enregistrerNom(depot)
                    : null,
                child: Text(l.save),
              ),
            ),
            if (_erreur != null) ...[
              const SizedBox(height: 8),
              Text(_erreur!, style: TextStyle(color: rouge)),
            ],
            const SizedBox(height: 16),
          ],
          ChoixLangue(key: const Key('account-language'), depot: depot),
          if (profil != null) ...[
            const SizedBox(height: 8),
            SwitchListTile(
              key: const Key('account-public-link'),
              contentPadding: EdgeInsets.zero,
              title: Text(l.publicLinkSetting),
              subtitle: Text(l.publicLinkSettingHelp),
              value: profil.lienPublic,
              onChanged: (v) => depot.modifierLienPublic(v),
            ),
          ],
          const Divider(height: 32),
          Card(
            child: ListTile(
              key: const Key('account-delete'),
              leading: Icon(Icons.delete_forever_outlined, color: rouge),
              title: Text(l.deleteAccount),
              subtitle: Text(l.deleteAccountHint),
              trailing: const Icon(Icons.chevron_right),
              onTap: () => Navigator.of(context).push(
                MaterialPageRoute(
                  builder: (_) => const SupprimerCompteScreen(),
                ),
              ),
            ),
          ),
          const PiedDePage(),
        ],
      ),
    );
  }
}
