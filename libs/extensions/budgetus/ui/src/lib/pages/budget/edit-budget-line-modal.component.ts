import {
  ChangeDetectionStrategy,
  Component,
  OnInit,
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  IonButton,
  IonButtons,
  IonContent,
  IonFooter,
  IonHeader,
  IonIcon,
  IonInput,
  IonItem,
  IonLabel,
  IonList,
  IonSelect,
  IonSelectOption,
  IonTitle,
  IonToggle,
  IonToolbar,
} from '@ionic/angular';
import {
  IBudgetLineItem,
  IBudgetOverridePatch,
} from '@sneat/extension-budgetus-contract';
import { SneatBaseModalComponent } from '@sneat/ui';

// A focused edit modal for a single budget line item's override: the target
// amount (esp. for gift lines with no derived amount) and the Surpriseless
// surprise-hide flag. Structured per sneat-specs modals.md: header (title +
// close) / content (fields) / footer (Cancel + primary Save). Dismisses with
// an IBudgetOverridePatch on save, or role:'cancel' with no data otherwise —
// the caller (BudgetPageComponent) is responsible for calling
// IBudgetusService.setOverride() and toasting the result.
@Component({
  selector: 'budgetus-edit-budget-line-modal',
  templateUrl: './edit-budget-line-modal.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    FormsModule,
    IonHeader,
    IonToolbar,
    IonTitle,
    IonButtons,
    IonButton,
    IonIcon,
    IonContent,
    IonList,
    IonItem,
    IonLabel,
    IonInput,
    IonSelect,
    IonSelectOption,
    IonToggle,
    IonFooter,
  ],
})
export class EditBudgetLineModalComponent
  extends SneatBaseModalComponent
  implements OnInit
{
  /**
   * A PLAIN public field, deliberately not `input()`.
   *
   * Ionic hands `componentProps` to the component through AngularDelegate, which
   * only uses `componentRef.setInput` when the app opted into
   * `useSetInputAPI` — and that config defaults to FALSE. Otherwise it does
   * `Object.assign(instance, params)`, which overwrites the property itself. An
   * `InputSignal` assigned that way stops being a function, so the first
   * `this.lineItem()` throws a TypeError before any of this component's logic
   * runs — i.e. the modal never opens.
   */
  lineItem?: IBudgetLineItem;

  /**
   * The amount the user types, in MAJOR units (12.34).
   *
   * IMoney.value is integer MINOR units, so this is the one place the two
   * representations meet: divide by 100 on the way in, multiply by 100 on the
   * way out. Binding the raw minor-unit value to the input would show 1234 for
   * €12.34 and silently save €1,234.00 the moment the user pressed Save.
   */
  protected targetValue = 0;
  protected targetCurrency = 'EUR';
  protected isSurprise = false;

  /** The value seeded into the field, to detect "the user did not touch it". */
  private seededValue = 0;

  ngOnInit(): void {
    const lineItem = this.lineItem;
    // The field is a MONTHLY target, so it must be seeded with a monthly
    // figure. `amount` is the raw per-term price — for a yearly membership that
    // is the whole year's cost, and seeding it here turned €1,200/year into a
    // €1,200/month target: €14,400 across the window, from a member who only
    // opened the modal and pressed Save. `monthlyAmount` is the number the list
    // row beside it already shows.
    //
    // `amount` remains the last resort for lines that have no monthly figure at
    // all — an amountless renewal (which seeds 0) and an unsupported-term line,
    // where the real per-term amount is the only number there is.
    const seedAmount =
      lineItem?.targetAmount ?? lineItem?.monthlyAmount ?? lineItem?.amount;
    this.targetValue = minorToMajor(seedAmount?.value ?? 0);
    this.targetCurrency = seedAmount?.currency ?? 'EUR';
    this.isSurprise = !!lineItem?.isSurprise;
    this.seededValue = this.targetValue;
  }

  protected cancel(): void {
    this.dismissModal(undefined, 'cancel');
  }

  protected save(): void {
    const minorUnits = majorToMinor(this.targetValue);
    // Only send a target the user actually expressed. An amountless renewal
    // seeds the field at 0; emitting {value: 0} for it would turn a "no amount
    // recorded" line into a line that counts as 0.00 in the totals — exactly the
    // fake zero the projection refuses to produce.
    const hasTarget = minorUnits > 0 && this.targetValue !== this.seededValue;
    const keepsExistingTarget =
      minorUnits > 0 && !!this.lineItem?.targetAmount;
    const patch: IBudgetOverridePatch = {
      ...(hasTarget || keepsExistingTarget
        ? {
            targetAmount: {
              currency: this.targetCurrency,
              value: minorUnits,
            },
          }
        : {}),
      isSurprise: this.isSurprise,
    };
    this.dismissModal(patch, 'save');
  }
}

/**
 * Minor units to the major-unit number a person types: 1234 -> 12.34.
 */
export function minorToMajor(minorUnits: number): number {
  return minorUnits / 100;
}

/**
 * A typed major-unit amount back to integer minor units: 12.34 -> 1234.
 *
 * Rounds, because 12.34 * 100 is 1233.9999999999998 in binary floating point —
 * truncating there would quietly lose a cent on a great many amounts.
 */
export function majorToMinor(majorUnits: number): number {
  return Math.round(majorUnits * 100);
}
