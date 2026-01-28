<script lang="ts" setup>
import TypeBadges from '@/components/TypeBadges.vue';
const props = defineProps(['id','name','image','type1','type2'])
</script>

<template>
  <a class="flex flex-col gap-2 btn btn-soft h-60 w-58" :href="'/name/'+name">
    <div class="flex flex-col gap-2 capitalize justify-between">
      <div class="capitalize flex flex-row justify-center gap-2 text-lg font-bold">
        <div>#{{props.id}}</div> <div>-</div> <div>{{ props.name }}</div>
      </div>
      <div class="flex flex-row justify-center">
        <img class="h-32 w-32" :src="'/pokemon/'+props.id+'.png'" :alt="props.name" >
      </div>
            <div class="flex flex-row gap-2 justify-center">
              <TypeBadges :type1="props.type1" :type2="props.type2" />
            </div>
          </div>
          <br />
        </a>
</template>
