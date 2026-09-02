import {
  ChangeDetectionStrategy,
  Component,
  input,
  output,
} from '@angular/core';
import {
  IonButton,
  IonCard,
  IonCardContent,
  IonCardHeader,
  IonCardSubtitle,
  IonCardTitle,
  IonNote,
  IonSpinner,
} from '@ionic/angular';

/**
 * The wording of the import prompt. Structurally identical to the runtime's
 * `OVERRIDES_MIGRATION_PROMPT`, which is the single source of the actual words.
 *
 * It is retyped rather than imported because this library is `layer:ui` and the
 * migration service lives in `layer:runtime`; the workspace's own module
 * boundaries allow a UI library to depend on the contract package and other UI
 * only. The host — the composition root, and the only layer permitted to see
 * both — passes the constant in.
 */
export interface IImportBudgetTargetsPrompt {
  readonly title: string;
  readonly body: string;
  readonly detail: string;
  readonly confirm: string;
  readonly dismiss: string;
}

/**
 * Offers to move this device's budget targets into the space.
 *
 * Deliberately an explicit ask, not a background job. Targets set on one device
 * have never been visible to anyone else; importing them makes them readable by
 * every member of the space, and the member gets to decide that.
 *
 * The card holds no logic and reads no storage: it renders the words it is
 * given and reports which button was pressed. The wording arrives from the
 * runtime's `OVERRIDES_MIGRATION_PROMPT` so the promise the import is made
 * under lives next to the code that acts on the answer, and cannot be quietly
 * reworded in a template.
 *
 * **Not mounted anywhere yet.** A host places it above the budget list once it
 * has opted into the shared overrides store, binds `confirmed` to
 * `BudgetusOverridesMigrationService.importLocalOverrides()` and `dismissed` to
 * `dismissImport()`, and shows it only while `shouldOfferImport()` is true.
 * Until a host has a shared store, there is nothing to import into and offering
 * the import would be a lie.
 */
@Component({
  selector: 'budgetus-import-budget-targets-card',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    IonButton,
    IonCard,
    IonCardContent,
    IonCardHeader,
    IonCardSubtitle,
    IonCardTitle,
    IonNote,
    IonSpinner,
  ],
  templateUrl: './import-budget-targets-card.component.html',
})
export class ImportBudgetTargetsCardComponent {
  /** The words to show. Pass the runtime's OVERRIDES_MIGRATION_PROMPT. */
  readonly prompt = input.required<IImportBudgetTargetsPrompt>();

  /** True while the host's import is in flight; both buttons are disabled. */
  readonly busy = input(false);

  /** The member agreed: import and share. */
  readonly confirmed = output<void>();

  /** The member declined: keep the targets on this device. */
  readonly dismissed = output<void>();
}
