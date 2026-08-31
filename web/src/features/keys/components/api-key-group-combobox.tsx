/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { Check, ChevronsUpDown } from 'lucide-react'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from '@/components/ui/command'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'
import { useMediaQuery } from '@/hooks'
import { cn } from '@/lib/utils'

import {
  AUTO_GROUP_FRAME_CLASS_NAME,
  AutoGroupFlowBorder,
  GroupRatioBadge,
} from './auto-group-visuals'

// R16-5: `kind` comes from GET /api/user/self/groups and says which
// namespace a group belongs to. That endpoint returns tiers, commercial
// groups and upstream channel groups in one flat map, which makes a user
// identity ("bestie") and a routing target ("claude-max") visually
// indistinguishable in the picker. Optional, so an older backend simply
// renders no badge.
export type ApiKeyGroupKind = 'tier' | 'commercial' | 'channel' | 'auto'

export type ApiKeyGroupOption = {
  value: string
  label: string
  desc?: string
  ratio?: number | string
  kind?: ApiKeyGroupKind
  // R21-A: RPM ceiling for this group + its measurement window, forwarded
  // from `/api/user/self/groups` (kind=channel gets a shared upstream
  // ceiling). Optional so an older backend without these fields simply
  // falls back to the R16-5 label. `rpm=0` means "no ceiling configured"
  // and the badge is hidden — see GroupKindBadge for the branch.
  rpm?: number
  rpmWindowMinutes?: number
}

// GroupKindBadge renders the namespace hint next to a group name. R16-5
// shipped it as a muted pill for tier / channel and an amber pill for
// commercial. R21-A repurposes the `channel` branch: instead of the flat
// word "channel", we now show the concrete "1000 RPM" ceiling (with a K
// suffix over 10000 to keep the pill compact), because the raw number is
// the actionable signal a user needs to plan around. Tier stays as
// "档位/tier" text (the concurrency limit lives on the API 限额 card, per
// R21-B) and commercial keeps its amber identity signal. `auto` and
// undefined `kind` still render nothing. Exported for the R17-A / R18
// tests that pin badge output shape across the four call sites.
export function GroupKindBadge({
  kind,
  rpm,
}: {
  kind?: ApiKeyGroupKind
  rpm?: number
}) {
  const { t } = useTranslation()
  if (!kind || kind === 'auto') return null

  // R21-A channel branch: skip the badge entirely when the backend hasn't
  // configured an RPM ceiling. Showing "0 RPM" would read as "you can't
  // send anything" which is the opposite of the actual meaning ("no
  // ceiling recorded"). An undefined rpm (older backend) falls into the
  // same skip so a rolling deploy doesn't briefly paint every channel
  // group with a misleading zero.
  if (kind === 'channel') {
    if (!rpm || rpm <= 0) return null
    const label =
      rpm >= 10000
        ? t('keys.rateBadge.rpmLabelK', { rpmK: Math.round(rpm / 1000) })
        : t('keys.rateBadge.rpmLabel', { rpm })
    const tooltip = t('keys.rateBadge.channelTooltip', { rpm })
    return (
      <span
        title={tooltip}
        className={cn(
          'shrink-0 rounded px-1.5 py-0.5 text-[10px] leading-none font-medium',
          'bg-muted text-muted-foreground'
        )}
      >
        {label}
      </span>
    )
  }

  const label =
    kind === 'tier'
      ? t('keys.groupKind.tier')
      : t('keys.groupKind.commercial')

  const tooltip =
    kind === 'tier'
      ? t('keys.rateBadge.tierTooltip')
      : t('keys.rateBadge.commercialTooltip')

  return (
    <span
      title={tooltip}
      className={cn(
        'shrink-0 rounded px-1.5 py-0.5 text-[10px] leading-none font-medium',
        kind === 'commercial'
          ? 'bg-amber-500/15 text-amber-700 dark:text-amber-400'
          : 'bg-muted text-muted-foreground'
      )}
    >
      {label}
    </span>
  )
}

type ApiKeyGroupComboboxProps = {
  options: ApiKeyGroupOption[]
  value?: string
  onValueChange: (value: string) => void
  placeholder?: string
  disabled?: boolean
}

export function ApiKeyGroupCombobox({
  options,
  value,
  onValueChange,
  placeholder,
  disabled,
}: ApiKeyGroupComboboxProps) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const [searchValue, setSearchValue] = useState('')
  const shouldReduceMotion = useMediaQuery('(prefers-reduced-motion: reduce)')
  const selectedOption = options.find((option) => option.value === value)
  const isAutoSelected = selectedOption?.value === 'auto'

  const filteredOptions = useMemo(() => {
    const search = searchValue.trim().toLowerCase()
    if (!search) return options

    return options.filter((option) => {
      const ratioText = String(option.ratio ?? '').toLowerCase()
      return (
        option.value.toLowerCase().includes(search) ||
        option.label.toLowerCase().includes(search) ||
        option.desc?.toLowerCase().includes(search) ||
        ratioText.includes(search)
      )
    })
  }, [options, searchValue])

  const handleSelect = (selectedValue: string) => {
    onValueChange(selectedValue)
    setOpen(false)
    setSearchValue('')
  }

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger
        render={
          <Button
            type='button'
            variant='outline'
            role='combobox'
            aria-expanded={open}
            data-auto-group-effect={isAutoSelected ? 'trigger' : undefined}
            disabled={disabled}
            className={cn(
              'border-input bg-muted/40 hover:bg-muted/55 hover:text-foreground active:bg-background data-popup-open:border-ring data-popup-open:bg-background data-popup-open:ring-ring/20 relative h-auto min-h-14 w-full justify-between gap-2 rounded-lg px-3 py-2 text-start shadow-none transition-[background-color,border-color,box-shadow] duration-150 data-popup-open:ring-[3px] sm:min-h-20 sm:gap-3 sm:px-4 sm:py-3',
              isAutoSelected &&
                cn(
                  AUTO_GROUP_FRAME_CLASS_NAME,
                  'hover:border-primary/55 data-popup-open:border-primary/55 data-popup-open:ring-primary/20'
                )
            )}
          />
        }
      >
        {isAutoSelected && (
          <AutoGroupFlowBorder shouldReduceMotion={shouldReduceMotion} />
        )}
        <span className='flex min-w-0 flex-1 items-center justify-between gap-2 sm:gap-3'>
          <span className='min-w-0'>
            {/*
              R18 (R16-5 follow-up): the badge sits inline with the label so
              the collapsed trigger surfaces the same identity/routing signal
              as the expanded CommandItem. `flex + min-w-0` on the row keeps
              the label truncatable while the pill stays fully visible
              (shrink-0 on the badge itself). `auto` / undefined `kind` still
              render nothing, so the layout is unchanged for anonymous or
              older-backend selections.
            */}
            <span className='flex items-center gap-1.5'>
              <span className='min-w-0 truncate font-medium'>
                {selectedOption?.label || placeholder || t('Select a group')}
              </span>
              <GroupKindBadge
                kind={selectedOption?.kind}
                rpm={selectedOption?.rpm}
              />
            </span>
            {selectedOption?.desc && (
              <span className='text-muted-foreground block truncate text-[11px] sm:text-xs'>
                {selectedOption.desc}
              </span>
            )}
          </span>
          <span className='hidden sm:block'>
            <GroupRatioBadge
              ratio={selectedOption?.ratio}
              isAuto={isAutoSelected}
              shouldReduceMotion={shouldReduceMotion}
            />
          </span>
        </span>
        <ChevronsUpDown
          aria-hidden='true'
          className='size-4 shrink-0 opacity-50'
        />
      </PopoverTrigger>
      <PopoverContent
        className='data-closed:zoom-out-100 data-open:zoom-in-100 data-[side=bottom]:slide-in-from-top-0 data-[side=left]:slide-in-from-right-0 data-[side=right]:slide-in-from-left-0 data-[side=top]:slide-in-from-bottom-0 w-[var(--anchor-width)] overflow-hidden rounded-xl p-0 shadow-lg data-closed:duration-75 data-open:duration-100'
        onWheel={(event) => event.stopPropagation()}
        onTouchMove={(event) => event.stopPropagation()}
        onPointerDown={(event) => event.stopPropagation()}
      >
        <Command shouldFilter={false}>
          <CommandInput
            placeholder={t('Search...')}
            value={searchValue}
            onValueChange={setSearchValue}
          />
          <CommandList className='max-h-[360px]'>
            <CommandEmpty>{t('No group found.')}</CommandEmpty>
            <CommandGroup>
              {filteredOptions.map((option) => {
                const isAutoOption = option.value === 'auto'

                return (
                  <CommandItem
                    key={option.value}
                    value={option.value}
                    data-auto-group-effect={isAutoOption ? 'option' : undefined}
                    onSelect={() => handleSelect(option.value)}
                    className={cn(
                      'data-[selected=true]:bg-muted items-start gap-3 rounded-lg px-3 py-3 transition-colors',
                      isAutoOption &&
                        cn(
                          AUTO_GROUP_FRAME_CLASS_NAME,
                          'border-primary/35 data-[selected=true]:border-primary/55'
                        )
                    )}
                  >
                    {isAutoOption && (
                      <AutoGroupFlowBorder
                        shouldReduceMotion={shouldReduceMotion}
                      />
                    )}
                    <Check
                      aria-hidden='true'
                      className={cn(
                        'mt-0.5 size-4',
                        value === option.value ? 'opacity-100' : 'opacity-0'
                      )}
                    />
                    <span className='min-w-0 flex-1'>
                      <span className='flex items-center gap-1.5'>
                        <span className='truncate font-medium'>
                          {option.label}
                        </span>
                        <GroupKindBadge kind={option.kind} rpm={option.rpm} />
                      </span>
                      {option.desc && (
                        <span className='text-muted-foreground block truncate text-xs'>
                          {option.desc}
                        </span>
                      )}
                    </span>
                    <GroupRatioBadge
                      ratio={option.ratio}
                      isAuto={isAutoOption}
                      shouldReduceMotion={shouldReduceMotion}
                    />
                  </CommandItem>
                )
              })}
            </CommandGroup>
          </CommandList>
        </Command>
      </PopoverContent>
    </Popover>
  )
}
