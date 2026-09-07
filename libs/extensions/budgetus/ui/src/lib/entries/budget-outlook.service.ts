import { inject, Injectable } from '@angular/core';
import { SneatApiService } from '@sneat/api';
import { firstValueFrom } from 'rxjs';
import {
  IBudgetOutlookRequest,
  IBudgetOutlookResponse,
} from './budget-outlook';

export const BUDGET_OUTLOOK_ENDPOINT = 'budgetus/outlook';

@Injectable({ providedIn: 'root' })
export class BudgetOutlookService {
  private readonly sneatApiService = inject(SneatApiService);

  get(request: IBudgetOutlookRequest): Promise<IBudgetOutlookResponse> {
    return firstValueFrom(
      this.sneatApiService.post<IBudgetOutlookResponse>(
        BUDGET_OUTLOOK_ENDPOINT,
        request,
      ),
    );
  }
}
