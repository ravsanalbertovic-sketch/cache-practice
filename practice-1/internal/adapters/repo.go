package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
	"math"
	"math/rand/v2"
	"ravsanalbertovic-sketch/cache-practice/practice-1/internal/basic"
	"ravsanalbertovic-sketch/cache-practice/practice-1/internal/entity"
	"ravsanalbertovic-sketch/cache-practice/practice-1/internal/usecase"
	"time"
)

const (
	productKey     = "product:"
	list           = "list"
	productTTL     = time.Minute * 2
	recomputeCache = time.Millisecond * 5
)

type DB interface {
	Save(ctx context.Context, product entity.Product) error
	Get(ctx context.Context, id string) (entity.Product, error)
	GetAll(ctx context.Context) ([]entity.Product, error)
	Update(ctx context.Context, product entity.Product) error
	Delete(ctx context.Context, id string) error
}

type RepoCacheAside struct {
	db    DB
	rdb   *redis.Client
	group singleflight.Group
}

type RepoThunderingHerd struct {
	db  DB
	rdb *redis.Client
}

func NewRepo(db DB, rdb *redis.Client, whichCacheUse string) usecase.Repo {
	switch whichCacheUse {
	case basic.CacheAside:
		return &RepoCacheAside{
			db:  db,
			rdb: rdb,
		}
	case basic.ThunderingHerd:
		return RepoThunderingHerd{
			db:  db,
			rdb: rdb,
		}
	default:
		return nil
	}
}

type Product struct {
	Id    string `json:"id"`
	Title string `json:"title"`
}

func (r *RepoCacheAside) Save(ctx context.Context, product entity.Product) error {
	//TODO фильтр title
	if err := r.rdb.Del(ctx, productKey+list).Err(); err != nil {
		return err
	}
	if err := r.db.Save(ctx, product); err != nil {
		return err
	}
	body, err := encodeProduct(product)
	if err == nil {
		r.rdb.Set(ctx, productKey+product.ID(), body, productTTL)
	}
	return nil
}

func (r *RepoCacheAside) Get(ctx context.Context, id string) (entity.Product, error) {
	body := make([]byte, 0)
	if err := r.xFetch(ctx, productKey+id, time.Now(), recomputeCache, func(ctx context.Context, key string) error {
		product, err := r.db.Get(ctx, id)
		if err != nil {
			return err
		}
		bytes, err := encodeProduct(product)
		if err == nil {
			r.rdb.Set(ctx, productKey+id, bytes, productTTL)
		}
		return nil
	}, body); err != nil {
		product, err := r.db.Get(ctx, id)
		if err != nil {
			return entity.Product{}, err
		}
		return product, nil
	}
	return decodeProduct(body)
}

func (r *RepoCacheAside) GetAll(ctx context.Context) ([]entity.Product, error) {
	body := make([]byte, 0)
	if err := r.xFetch(ctx, productKey+list, time.Now(), recomputeCache, func(ctx context.Context, key string) error {
		products, err := r.db.GetAll(ctx)
		if err != nil {
			return err
		}
		bytes, err := encodeProducts(products)
		if err == nil {
			r.rdb.Set(ctx, productKey+list, bytes, productTTL)
		}
		return nil
	}, body); err != nil {
		products, err := r.db.GetAll(ctx)
		if err != nil {
			return nil, err
		}
		return products, nil
	}
	return decodeProducts(body)
}

func (r *RepoCacheAside) Update(ctx context.Context, product entity.Product) error {
	old, err := r.db.Get(ctx, product.ID())
	if err != nil {
		return err
	}
	if old.Title() == product.Title() {
		return fmt.Errorf("nothing updating :%w", basic.ErrInvalidArgument)
	}
	if err = r.rdb.Del(ctx, productKey+product.ID(), productKey+list).Err(); err != nil {
		return err
	}
	if err = r.db.Update(ctx, product); err != nil {
		return err
	}
	body, err := encodeProduct(product)
	if err == nil {
		r.rdb.Set(ctx, productKey+product.ID(), body, productTTL)
	}
	return nil
}

func (r *RepoCacheAside) Delete(ctx context.Context, id string) error {
	if err := r.rdb.Del(ctx, productKey+id, productKey+list).Err(); err != nil {
		return err
	}
	if err := r.db.Delete(ctx, id); err != nil {
		return err
	}
	return nil
}

func encodeProduct(product entity.Product) ([]byte, error) {
	body, err := json.Marshal(Product{
		Id:    product.ID(),
		Title: product.Title(),
	})
	if err != nil {
		return nil, err
	}
	return body, nil
}

func encodeProducts(products []entity.Product) ([]byte, error) {
	sl := make([]Product, len(products))
	for i := 0; i < len(products); i++ {
		v := products[i]
		sl[i] = Product{
			Id:    v.ID(),
			Title: v.Title(),
		}
	}
	body, err := json.Marshal(sl)
	if err != nil {
		return nil, err
	}
	return body, nil
}

func decodeProduct(data []byte) (entity.Product, error) {
	var p Product
	if err := json.Unmarshal(data, &p); err != nil {
		return entity.Product{}, err
	}
	return *entity.NewProduct(p.Id, p.Title), nil
}

func decodeProducts(data []byte) ([]entity.Product, error) {
	var sl []Product
	if err := json.Unmarshal(data, &sl); err != nil {
		return nil, err
	}
	products := make([]entity.Product, len(sl))
	for i := 0; i < len(sl); i++ {
		products[i] = *entity.NewProduct(sl[i].Id, sl[i].Title)
	}
	return products, nil
}

const beta = 1.0

func (r *RepoCacheAside) xFetch(ctx context.Context, key string, now time.Time, recompute time.Duration, updFunc func(ctx context.Context, key string) error, val interface{}) error {
	if _, err, _ := r.group.Do(key, func() (any, error) {
		cmd := r.rdb.TTL(ctx, key)
		if err := cmd.Err(); err != nil {
			return nil, err
		}
		if cmd.Val() == -2 {
			return nil, updFunc(ctx, key)
		}
		expirationTime := now.Add(cmd.Val())
		random := 1 - rand.Float64()
		gap := time.Duration(-float64(recompute) * beta * math.Log(random))
		if now.Add(gap).After(expirationTime) {
			go updFunc(context.WithoutCancel(ctx), key)
		}
		return nil, nil
	}); err != nil {
		r.rdb.Del(ctx, key)
		return err
	}
	cmd := r.rdb.Get(ctx, key)
	if err := cmd.Err(); err != nil {
		return err
	}
	return cmd.Scan(val)
}

func (r RepoThunderingHerd) Save(ctx context.Context, product entity.Product) error {
	if err := r.db.Save(ctx, product); err != nil {
		return err
	}

	data, err := encodeProduct(product)
	if err != nil {
		return fmt.Errorf("encode product: %w", err)
	}

	if err := r.rdb.Set(ctx, productKey+product.ID(), data, productTTL).Err(); err != nil {
		return fmt.Errorf("redis set: %w", err)
	}

	_ = r.rdb.Del(ctx, list).Err()
	return nil
}

func (r RepoThunderingHerd) Get(ctx context.Context, id string) (entity.Product, error) {
	key := productKey + id

	val, err := r.rdb.Get(ctx, key).Bytes()
	if err == nil {
		if product, err := decodeProduct(val); err == nil {
			return product, nil
		}
	}

	product, err := r.db.Get(ctx, id)
	if err != nil {
		return entity.Product{}, err
	}

	if data, err := encodeProduct(product); err == nil {
		_ = r.rdb.Set(ctx, key, data, productTTL).Err()
	}

	return product, nil
}

func (r RepoThunderingHerd) GetAll(ctx context.Context) ([]entity.Product, error) {
	val, err := r.rdb.Get(ctx, list).Bytes()
	if err == nil {
		if products, err := decodeProducts(val); err == nil {
			return products, nil
		}
	}

	products, err := r.db.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	if data, err := encodeProducts(products); err == nil {
		_ = r.rdb.Set(ctx, list, data, productTTL).Err()
	}

	return products, nil
}

func (r RepoThunderingHerd) Update(ctx context.Context, product entity.Product) error {
	if err := r.db.Update(ctx, product); err != nil {
		return err
	}

	data, err := encodeProduct(product)
	if err != nil {
		return fmt.Errorf("encode product: %w", err)
	}

	if err := r.rdb.Set(ctx, productKey+product.ID(), data, productTTL).Err(); err != nil {
		return fmt.Errorf("redis set: %w", err)
	}

	_ = r.rdb.Del(ctx, list).Err()
	return nil
}

func (r RepoThunderingHerd) Delete(ctx context.Context, id string) error {
	if err := r.db.Delete(ctx, id); err != nil {
		return err
	}

	if err := r.rdb.Del(ctx, productKey+id, list).Err(); err != nil {
		return fmt.Errorf("redis del: %w", err)
	}

	return nil
}

/*func (r *RepoCacheAside) refreshCacheAsync(ctx context.Context, key string) {
	if key == productKey+list {
		products, err := r.db.GetAll(ctx)
		if err == nil {
			if body, err := json.Marshal(products); err == nil {
				r.rdb.Set(ctx, key, body, productTTL)
			}
		}
	} else if id, ex := strings.CutPrefix(key, productKey); ex {
		product, err := r.db.Get(ctx, id)
		if err == nil {
			if body, err := json.Marshal(product); err == nil {
				r.rdb.Set(ctx, productKey+id, body, productTTL)
			}
		}
	}
}*/

/*func (r *RepoCacheAside) Get(ctx context.Context, id string) (entity.Product, error) {
	cmd := r.rdb.Get(ctx, productKey+id)
	if err := cmd.Err(); err != nil && errors.Is(err, redis.Nil) {
		product, err, _ := r.group.Do(productKey+id, func() (any, error) {
			product, err := r.db.Get(ctx, id)
			if err != nil {
				return nil, err
			}
			body, err := encodeProduct(product)
			if err == nil {
				r.rdb.Set(ctx, productKey+id, body, productTTL)
			}
			return product, nil
		})
		if err != nil {
			return entity.Product{}, err
		}
		return product.(entity.Product), nil
	}
	body := make([]byte, 0)
	if err := cmd.Scan(&body); err != nil {
		return entity.Product{}, err
	}
	var product Product
	if err := json.Unmarshal(body, &product); err != nil {
		return entity.Product{}, err
	}
	return *entity.NewProduct(product.Id, product.Title), nil
}*/

/*func (r *RepoCacheAside) GetAll(ctx context.Context) ([]entity.Product, error) {
	cmd := r.rdb.Get(ctx, productKey+list)
	if err := cmd.Err(); err != nil && errors.Is(err, redis.Nil) {
		products, err, _ := r.group.Do(productKey+list, func() (any, error) {
			products, err := r.db.GetAll(ctx)
			if err != nil {
				return nil, err
			}
			body, err := encodeProducts(products)
			if err == nil {
				r.rdb.Set(ctx, productKey+list, body, productTTL)
			}
			return products, nil
		})
		if err != nil {
			return nil, err
		}
		return products.([]entity.Product), nil
	}
	body := make([]byte, 0)
	if err := cmd.Scan(&body); err != nil {
		return nil, err
	}
	var products []Product
	if err := json.Unmarshal(body, &products); err != nil {
		return nil, err
	}
	resp := make([]entity.Product, len(products))
	for i, v := range products {
		resp[i] = *entity.NewProduct(v.Id, v.Title)
	}
	return resp, nil
}*/
